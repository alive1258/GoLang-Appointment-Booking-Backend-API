package provider

import (
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"

	"appointment-booking-api/pkg/middleware"
	"appointment-booking-api/pkg/response"
)

type Handler struct{ svc *Service }

func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

type createProviderRequest struct {
	BusinessName string `json:"business_name" validate:"required,min=2"`
	Bio          string `json:"bio"`
	Phone        string `json:"phone"`
	Timezone     string `json:"timezone"`
}

func (h *Handler) Create(c echo.Context) error {
	userID, _ := uuid.Parse(c.Get(middleware.ContextUserID).(string))
	var req createProviderRequest
	if err := c.Bind(&req); err != nil {
		return response.BadRequest(c, "invalid request body", err.Error())
	}
	if err := c.Validate(req); err != nil {
		return response.BadRequest(c, "validation failed", err.Error())
	}
	p, err := h.svc.Create(c.Request().Context(), userID, req.BusinessName, req.Bio, req.Phone, req.Timezone)
	if err != nil {
		if err.Error() == "conflict" {
			return response.Conflict(c, "provider profile already exists")
		}
		return response.Internal(c, "failed to create provider")
	}
	return response.Created(c, "provider profile created", p)
}

func (h *Handler) List(c echo.Context) error {
	list, err := h.svc.List(c.Request().Context())
	if err != nil {
		return response.Internal(c, "failed to list providers")
	}
	return response.OK(c, "providers retrieved", list)
}

func (h *Handler) Detail(c echo.Context) error {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return response.BadRequest(c, "invalid provider id", nil)
	}
	p, err := h.svc.FindByID(c.Request().Context(), id)
	if err != nil {
		return response.NotFound(c, "provider not found")
	}
	return response.OK(c, "provider retrieved", p)
}

func (h *Handler) Update(c echo.Context) error {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return response.BadRequest(c, "invalid provider id", nil)
	}
	var req createProviderRequest
	if err := c.Bind(&req); err != nil {
		return response.BadRequest(c, "invalid request body", err.Error())
	}
	p, err := h.svc.Update(c.Request().Context(), id, req.BusinessName, req.Bio, req.Phone, req.Timezone)
	if err != nil {
		return response.NotFound(c, "provider not found")
	}
	return response.OK(c, "provider updated", p)
}