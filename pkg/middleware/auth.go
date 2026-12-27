package middleware

import (
	"strings"

	"github.com/labstack/echo/v4"

	"appointment-booking-api/pkg/response"
	"appointment-booking-api/pkg/utils"
)

const (
    ContextUserID = "user_id"
    ContextRole   = "role"
)

func Auth(secret string) echo.MiddlewareFunc {
    return func(next echo.HandlerFunc) echo.HandlerFunc {
        return func(c echo.Context) error {
            auth := c.Request().Header.Get("Authorization")
            if auth == "" {
                return response.Unauthorized(c, "missing authorization header")
            }
            parts := strings.Split(auth, " ")
            if len(parts) != 2 || parts[0] != "Bearer" {
                return response.Unauthorized(c, "invalid authorization header")
            }
            claims, err := utils.ParseToken(parts[1], secret)
            if err != nil {
                return response.Unauthorized(c, "invalid or expired token")
            }
            c.Set(ContextUserID, claims.UserID)
            c.Set(ContextRole, claims.Role)
            return next(c)
        }
    }
}