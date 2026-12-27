package review

import (
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"

	"appointment-booking-api/pkg/middleware"
	"appointment-booking-api/pkg/response"
)

type Handler struct{ svc *Service }

func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

type createReviewRequest struct {
	Rating  int    `json:"rating" validate:"required,min=1,max=5"`
	Comment string `json:"comment"`
}

func (h *Handler) Create(c echo.Context) error {
	apptID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return response.BadRequest(c, "invalid appointment id", nil)
	}
	userID, _ := uuid.Parse(c.Get(middleware.ContextUserID).(string))
	var req createReviewRequest
	if err := c.Bind(&req); err != nil {
		return response.BadRequest(c, "invalid request body", err.Error())
	}
	if err := c.Validate(req); err != nil {
		return response.BadRequest(c, "validation failed", err.Error())
	}
	rev, err := h.svc.Create(c.Request().Context(), apptID, uuid.Nil, userID, req.Rating, req.Comment)
	if err != nil {
		return response.Conflict(c, "could not create review")
	}
	return response.Created(c, "review submitted", rev)
}

func (h *Handler) ListByProvider(c echo.Context) error {
	providerID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return response.BadRequest(c, "invalid provider id", nil)
	}
	list, err := h.svc.ListByProvider(c.Request().Context(), providerID)
	if err != nil {
		return response.Internal(c, "failed to list reviews")
	}
	avg, _ := h.svc.Average(c.Request().Context(), providerID)
	return response.OK(c, "reviews retrieved", map[string]interface{}{
		"average": avg,
		"reviews": list,
	})
}

func (h *Handler) Update(c echo.Context) error {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return response.BadRequest(c, "invalid review id", nil)
	}
	var req createReviewRequest
	if err := c.Bind(&req); err != nil {
		return response.BadRequest(c, "invalid request body", err.Error())
	}
	if err := h.svc.Update(c.Request().Context(), id, req.Rating, req.Comment); err != nil {
		return response.Internal(c, "failed to update review")
	}
	return response.OK(c, "review updated", nil)
}

func (h *Handler) Delete(c echo.Context) error {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return response.BadRequest(c, "invalid review id", nil)
	}
	if err := h.svc.Delete(c.Request().Context(), id); err != nil {
		return response.Internal(c, "failed to delete review")
	}
	return response.OK(c, "review deleted", nil)
}