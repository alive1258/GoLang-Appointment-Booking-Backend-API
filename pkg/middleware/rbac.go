package middleware

import (
	"github.com/labstack/echo/v4"

	"appointment-booking-api/pkg/response"
)

func RequireRole(roles ...string) echo.MiddlewareFunc {
    allowed := make(map[string]bool)
    for _, r := range roles {
        allowed[r] = true
    }
    return func(next echo.HandlerFunc) echo.HandlerFunc {
        return func(c echo.Context) error {
            role, _ := c.Get(ContextRole).(string)
            if !allowed[role] {
                return response.Forbidden(c, "you do not have permission to access this resource")
            }
            return next(c)
        }
    }
}