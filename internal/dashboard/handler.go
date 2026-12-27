package dashboard

import (
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"

	"appointment-booking-api/pkg/middleware"
	"appointment-booking-api/pkg/response"
)

type Handler struct{ svc *Service }

func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

func (h *Handler) Provider(c echo.Context) error {
	providerID, _ := uuid.Parse(c.Get(middleware.ContextUserID).(string))
	stats, err := h.svc.ProviderDashboard(c.Request().Context(), providerID)
	if err != nil {
		return response.Internal(c, "failed to load dashboard")
	}
	return response.OK(c, "provider dashboard", stats)
}