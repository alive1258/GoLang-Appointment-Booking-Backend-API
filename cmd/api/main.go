package main

import (
	"context"
	"log"
	"net/http"
	"time"
	"uuid"

	"github.com/go-playground/validator/v10"
	"github.com/hibiken/asynq"
	"github.com/labstack/echo/v4"

	"appointment-booking-api/config"
	"appointment-booking-api/internal/admin"
	"appointment-booking-api/internal/appointment"
	"appointment-booking-api/internal/auth"
	"appointment-booking-api/internal/availability"
	"appointment-booking-api/internal/dashboard"
	"appointment-booking-api/internal/notification"
	"appointment-booking-api/internal/provider"
	"appointment-booking-api/internal/review"
	svcPkg "appointment-booking-api/internal/service"
	"appointment-booking-api/internal/user"
	"appointment-booking-api/pkg/database"
	"appointment-booking-api/pkg/middleware"
	"appointment-booking-api/pkg/redis"
	"appointment-booking-api/pkg/response"
)

type CustomValidator struct{ v *validator.Validate }

func (cv *CustomValidator) Validate(i interface{}) error { return cv.v.Struct(i) }

type providerAdapter struct{ svc *provider.Service }

func (a *providerAdapter) FindByID(ctx context.Context, id uuid.UUID) (interface{ GetTimezone() string }, error) {
	p, err := a.svc.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	return p, nil
}

type serviceAdapter struct{ m *svcPkg.Manager }

func (a *serviceAdapter) FindByID(ctx context.Context, id uuid.UUID) (*svcPkg.Service, error) {
	return a.m.FindByID(ctx, id)
}

type serviceInfoAdapter struct{ m *svcPkg.Manager }

func (a *serviceInfoAdapter) FindByID(ctx context.Context, id uuid.UUID) (*availability.ServiceInfo, error) {
	s, err := a.m.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	return &availability.ServiceInfo{
		DurationMinutes: s.DurationMinutes,
		BufferMinutes:   s.BufferMinutes,
	}, nil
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

	// Asynq client (optional — nil-safe)
	asynqClient := asynq.NewClient(asynq.RedisClientOpt{Addr: cfg.RedisHost + ":" + cfg.RedisPort})
	notifSvc := notification.NewService(asynqClient)

	e := echo.New()
	e.Validator = &CustomValidator{v: validator.New()}
	e.Use(middleware.CORS())
	e.Use(middleware.NewRateLimiter(100, time.Minute).Middleware())

	e.GET("/health", func(c echo.Context) error {
		return c.JSON(http.StatusOK, map[string]string{"status": "ok"})
	})

	// Repos & services
	authRepo := auth.NewRepository(db)
	authSvc := auth.NewService(authRepo, cfg)
	authHandler := auth.NewHandler(authSvc)

	userRepo := user.NewRepository(db)
	userSvc := user.NewService(userRepo)
	userHandler := user.NewHandler(userSvc)

	providerRepo := provider.NewRepository(db)
	providerSvc := provider.NewService(providerRepo)
	providerHandler := provider.NewHandler(providerSvc)

	serviceRepo := svcPkg.NewRepository(db)
	serviceMgr := svcPkg.NewManager(serviceRepo)
	serviceHandler := svcPkg.NewHandler(serviceMgr)

	availRepo := availability.NewRepository(db)
	availSvc := availability.NewService(availRepo, &providerAdapter{providerSvc}, &serviceInfoAdapter{serviceMgr})
	availHandler := availability.NewHandler(availSvc)

	apptRepo := appointment.NewRepository(db)
	apptSvc := appointment.NewService(
		apptRepo,
		availSvc,
		&serviceAdapter{serviceMgr},
		&providerAdapter{providerSvc},
	)
	apptHandler := appointment.NewHandler(apptSvc)

	reviewRepo := review.NewRepository(db)
	reviewSvc := review.NewService(reviewRepo)
	reviewHandler := review.NewHandler(reviewSvc)

	adminSvc := admin.NewService(db)
	adminHandler := admin.NewHandler(adminSvc)

	dashSvc := dashboard.NewService(db)
	dashHandler := dashboard.NewHandler(dashSvc)

	_ = notifSvc

	api := e.Group("/api/v1")

	// Public routes
	api.POST("/auth/register", authHandler.Register)
	api.POST("/auth/login", authHandler.Login)
	api.POST("/auth/refresh", authHandler.Refresh)
	api.POST("/auth/logout", authHandler.Logout)
	api.GET("/providers", providerHandler.List)
	api.GET("/providers/:id", providerHandler.Detail)
	api.GET("/providers/:id/services", serviceHandler.List)
	api.GET("/providers/:id/reviews", reviewHandler.ListByProvider)
	api.GET("/providers/:id/working-hours", availHandler.ListWorkingHours)
	api.GET("/providers/:id/available-slots", availHandler.GetAvailableSlots)
	api.GET("/services/:id", serviceHandler.Detail)

	// Authenticated routes
	protected := api.Group("")
	protected.Use(middleware.Auth(cfg.JWTAccessSecret))
	protected.GET("/auth/me", authHandler.Me)
	protected.GET("/users/me", userHandler.Me)
	protected.PATCH("/users/me", userHandler.UpdateMe)
	protected.PATCH("/users/me/password", userHandler.ChangePassword)
	protected.DELETE("/users/me", userHandler.DeactivateMe)

	protected.POST("/providers", providerHandler.Create)
	protected.PATCH("/providers/:id", providerHandler.Update)
	protected.POST("/providers/:id/services", serviceHandler.Create)
	protected.PATCH("/services/:id", serviceHandler.Update)
	protected.DELETE("/services/:id", serviceHandler.Delete)
	protected.PUT("/providers/me/working-hours", availHandler.SetWorkingHours)
	protected.POST("/providers/me/blocked-slots", availHandler.BlockSlot)
	protected.DELETE("/providers/me/blocked-slots/:id", availHandler.UnblockSlot)
	protected.GET("/providers/me/dashboard", dashHandler.Provider)

	protected.POST("/appointments", apptHandler.Create)
	protected.PATCH("/appointments/:id/cancel", apptHandler.Cancel)
	protected.PATCH("/appointments/:id/reschedule", apptHandler.Reschedule)
	protected.POST("/appointments/:id/reviews", reviewHandler.Create)
	protected.PATCH("/reviews/:id", reviewHandler.Update)
	protected.DELETE("/reviews/:id", reviewHandler.Delete)

	providerGroup := protected.Group("")
	providerGroup.Use(middleware.RequireRole("PROVIDER"))
	providerGroup.PATCH("/appointments/:id/confirm", apptHandler.Confirm)
	providerGroup.PATCH("/appointments/:id/complete", apptHandler.Complete)
	providerGroup.PATCH("/appointments/:id/reject", apptHandler.Reject)

	adminGroup := protected.Group("/admin")
	adminGroup.Use(middleware.RequireRole("ADMIN"))
	adminGroup.GET("/dashboard", adminHandler.Dashboard)
	adminGroup.PATCH("/providers/:id/approve", adminHandler.ApproveProvider)
	adminGroup.PATCH("/users/:id/status", adminHandler.SetUserStatus)

	e.HTTPErrorHandler = func(err error, c echo.Context) {
		if he, ok := err.(*echo.HTTPError); ok {
			msg := "error"
			if s, ok := he.Message.(string); ok {
				msg = s
			}
			_ = response.Custom(c, he.Code, msg, nil)
			return
		}
		_ = response.Internal(c, "internal server error")
	}

	log.Printf("API listening on :%s", cfg.AppPort)
	if err := e.Start(":" + cfg.AppPort); err != nil && err != http.ErrServerClosed {
		log.Fatalf("server error: %v", err)
	}
}