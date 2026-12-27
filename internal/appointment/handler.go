package appointment

import (
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"

	"appointment-booking-api/pkg/errors"
	"appointment-booking-api/pkg/middleware"
	"appointment-booking-api/pkg/response"
)

type Handler struct {
    svc *Service
}

func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

func (h *Handler) Create(c echo.Context) error {
    userID, _ := uuid.Parse(c.Get(middleware.ContextUserID).(string))
    var req CreateAppointmentRequest
    if err := c.Bind(&req); err != nil {
        return response.BadRequest(c, "invalid request body", err.Error())
    }
    if err := c.Validate(req); err != nil {
        return response.BadRequest(c, "validation failed", err.Error())
    }
    res, err := h.svc.Create(c.Request().Context(), userID, req)
    if err != nil {
        switch err {
        case errors.ErrSlotUnavailable:
            return response.Conflict(c, "selected slot is not available")
        case errors.ErrDoubleBooking:
            return response.Conflict(c, "this time slot is already booked")
        case errors.ErrNotFound:
            return response.NotFound(c, "service or provider not found")
        case errors.ErrBadRequest:
            return response.BadRequest(c, "invalid provider or service", nil)
        }
        return response.Internal(c, "failed to create appointment")
    }
    return response.Created(c, "appointment booked successfully", res)
}

func (h *Handler) Cancel(c echo.Context) error {
    userID, _ := uuid.Parse(c.Get(middleware.ContextUserID).(string))
    role, _ := c.Get(middleware.ContextRole).(string)
    id, err := uuid.Parse(c.Param("id"))
    if err != nil {
        return response.BadRequest(c, "invalid appointment id", nil)
    }
    if err := h.svc.Cancel(c.Request().Context(), userID, id, role == "PROVIDER"); err != nil {
        switch err {
        case errors.ErrForbidden:
            return response.Forbidden(c, "you cannot cancel this appointment")
        case errors.ErrInvalidTransition:
            return response.Conflict(c, "appointment cannot be cancelled in its current state")
        case errors.ErrNotFound:
            return response.NotFound(c, "appointment not found")
        }
        return response.Internal(c, "failed to cancel appointment")
    }
    return response.OK(c, "appointment cancelled", nil)
}

func (h *Handler) Confirm(c echo.Context) error {
    userID, _ := uuid.Parse(c.Get(middleware.ContextUserID).(string))
    id, err := uuid.Parse(c.Param("id"))
    if err != nil {
        return response.BadRequest(c, "invalid appointment id", nil)
    }
    if err := h.svc.Confirm(c.Request().Context(), userID, id); err != nil {
        switch err {
        case errors.ErrForbidden:
            return response.Forbidden(c, "not your appointment")
        case errors.ErrInvalidTransition:
            return response.Conflict(c, "invalid status transition")
        case errors.ErrNotFound:
            return response.NotFound(c, "appointment not found")
        }
        return response.Internal(c, "failed to confirm appointment")
    }
    return response.OK(c, "appointment confirmed", nil)
}

func (h *Handler) Complete(c echo.Context) error {
    userID, _ := uuid.Parse(c.Get(middleware.ContextUserID).(string))
    id, err := uuid.Parse(c.Param("id"))
    if err != nil {
        return response.BadRequest(c, "invalid appointment id", nil)
    }
    if err := h.svc.Complete(c.Request().Context(), userID, id); err != nil {
        switch err {
        case errors.ErrForbidden:
            return response.Forbidden(c, "not your appointment")
        case errors.ErrInvalidTransition:
            return response.Conflict(c, "invalid status transition")
        case errors.ErrNotFound:
            return response.NotFound(c, "appointment not found")
        }
        return response.Internal(c, "failed to complete appointment")
    }
    return response.OK(c, "appointment completed", nil)
}

func (h *Handler) Reject(c echo.Context) error {
    userID, _ := uuid.Parse(c.Get(middleware.ContextUserID).(string))
    id, err := uuid.Parse(c.Param("id"))
    if err != nil {
        return response.BadRequest(c, "invalid appointment id", nil)
    }
    if err := h.svc.Reject(c.Request().Context(), userID, id); err != nil {
        switch err {
        case errors.ErrForbidden:
            return response.Forbidden(c, "not your appointment")
        case errors.ErrInvalidTransition:
            return response.Conflict(c, "invalid status transition")
        case errors.ErrNotFound:
            return response.NotFound(c, "appointment not found")
        }
        return response.Internal(c, "failed to reject appointment")
    }
    return response.OK(c, "appointment rejected", nil)
}

func (h *Handler) Reschedule(c echo.Context) error {
    userID, _ := uuid.Parse(c.Get(middleware.ContextUserID).(string))
    id, err := uuid.Parse(c.Param("id"))
    if err != nil {
        return response.BadRequest(c, "invalid appointment id", nil)
    }
    var req RescheduleRequest
    if err := c.Bind(&req); err != nil {
        return response.BadRequest(c, "invalid request body", err.Error())
    }
    if err := c.Validate(req); err != nil {
        return response.BadRequest(c, "validation failed", err.Error())
    }
    if err := h.svc.Reschedule(c.Request().Context(), userID, id, req.StartTime); err != nil {
        switch err {
        case errors.ErrForbidden:
            return response.Forbidden(c, "not your appointment")
        case errors.ErrInvalidTransition:
            return response.Conflict(c, "appointment cannot be rescheduled")
        case errors.ErrNotFound:
            return response.NotFound(c, "appointment not found")
        }
        return response.Internal(c, "failed to reschedule appointment")
    }
    return response.OK(c, "appointment rescheduled", nil)
}