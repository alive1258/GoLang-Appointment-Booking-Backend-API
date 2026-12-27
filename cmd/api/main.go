package main

import (
	"context"
	"log"
	"net/http"
	"time"
	"uuid"

	"github.com/go-playground/validator/v10"
	"github.com/labstack/echo/v4"

	"appointment-booking-api/config"
	"appointment-booking-api/internal/appointment"
	"appointment-booking-api/internal/auth"
	"appointment-booking-api/internal/availability"
	"appointment-booking-api/internal/provider"
	svcPkg "appointment-booking-api/internal/service"
	"appointment-booking-api/pkg/database"
	"appointment-booking-api/pkg/middleware"
	"appointment-booking-api/pkg/redis"
	"appointment-booking-api/pkg/response"
)

type CustomValidator struct {
    v *validator.Validate
}

func (cv *CustomValidator) Validate(i interface{}) error {
    return cv.v.Struct(i)
}

func main() {
    cfg, err := config.Load()
    if err != nil {
        log.Fatalf("config load failed: %v", err)
    }

    db, err := database.Connect(cfg)
    if err != nil {
        log.Fatalf("database connect failed: %v", err)
    }
    _ = redis.Connect(cfg)

    e := echo.New()
    e.Validator = &CustomValidator{v: validator.New()}
    e.Use(middleware.CORS())
    e.Use(middleware.NewRateLimiter(100, time.Minute).Middleware())

    e.GET("/health", func(c echo.Context) error {
        return c.JSON(http.StatusOK, map[string]string{"status": "ok"})
    })

    // Repositories / Services
    authRepo := auth.NewRepository(db)
    authSvc := auth.NewService(authRepo, cfg)
    authHandler := auth.NewHandler(authSvc)

    providerSvc := provider.NewService(db)
    serviceMgr := svcPkg.NewServiceManager(db)
    availRepo := availability.NewRepository(db)
    availSvc := availability.NewService(availRepo, serviceMgr)

    apptRepo := appointment.NewRepository(db)
    apptSvc := appointment.NewService(
        apptRepo,
        availSvc,
        serviceMgr,
        &providerAdapter{providerSvc},
    )
    apptHandler := appointment.NewHandler(apptSvc)

    // Public routes
    api := e.Group("/api/v1")
    api.POST("/auth/register", authHandler.Register)
    api.POST("/auth/login", authHandler.Login)
    api.POST("/auth/refresh", authHandler.Refresh)
    api.POST("/auth/logout", authHandler.Logout)

    // Protected routes
    protected := api.Group("")
    protected.Use(middleware.Auth(cfg.JWTAccessSecret))
    protected.GET("/auth/me", authHandler.Me)
    protected.POST("/appointments", apptHandler.Create)
    protected.PATCH("/appointments/:id/cancel", apptHandler.Cancel)
    protected.PATCH("/appointments/:id/reschedule", apptHandler.Reschedule)

    providerGroup := protected.Group("")
    providerGroup.Use(middleware.RequireRole("PROVIDER"))
    providerGroup.PATCH("/appointments/:id/confirm", apptHandler.Confirm)
    providerGroup.PATCH("/appointments/:id/complete", apptHandler.Complete)
    providerGroup.PATCH("/appointments/:id/reject", apptHandler.Reject)

    e.HTTPErrorHandler = func(err error, c echo.Context) {
        if he, ok := err.(*echo.HTTPError); ok {
            _ = response.Custom(c, he.Code, he.Message.(string), nil)
            return
        }
        _ = response.Internal(c, "internal server error")
    }

    log.Printf("API listening on :%s", cfg.AppPort)
    if err := e.Start(":" + cfg.AppPort); err != nil && err != http.ErrServerClosed {
        log.Fatalf("server error: %v", err)
    }
}

type providerAdapter struct {
    svc *provider.Service
}

func (a *providerAdapter) FindByID(ctx context.Context, id uuid.UUID) (interface{ GetTimezone() string }, error) {
    p, err := a.svc.FindByID(ctx, id)
    if err != nil {
        return nil, err
    }
    return p, nil
}