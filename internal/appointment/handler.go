package availability

import (
	"time"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"

	"appointment-booking-api/pkg/middleware"
	"appointment-booking-api/pkg/response"
)

type Handler struct{ svc *Service }

func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

type workingHourInput struct {
	DayOfWeek   int16  `json:"day_of_week" validate:"min=0,max=6"`
	StartTime   string `json:"start_time" validate:"required"`
	EndTime     string `json:"end_time" validate:"required"`
	IsAvailable bool   `json:"is_available"`
}

type setWorkingHoursRequest struct {
	Hours []workingHourInput `json:"hours" validate:"required"`
}

func (h *Handler) SetWorkingHours(c echo.Context) error {
	providerID, _ := uuid.Parse(c.Get(middleware.ContextUserID).(string))
	var req setWorkingHoursRequest
	if err := c.Bind(&req); err != nil {
		return response.BadRequest(c, "invalid request body", err.Error())
	}
	if err := c.Validate(req); err != nil {
		return response.BadRequest(c, "validation failed", err.Error())
	}
	whs := make([]WorkingHour, 0, len(req.Hours))
	for _, h := range req.Hours {
		whs = append(whs, WorkingHour{
			DayOfWeek:   h.DayOfWeek,
			StartTime:   h.StartTime,
			EndTime:     h.EndTime,
			IsAvailable: h.IsAvailable,
		})
	}
	if err := h.svc.repo.ReplaceWorkingHours(c.Request().Context(), providerID, whs); err != nil {
		return response.Internal(c, "failed to save working hours")
	}
	return response.OK(c, "working hours saved", nil)
}

func (h *Handler) ListWorkingHours(c echo.Context) error {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return response.BadRequest(c, "invalid provider id", nil)
	}
	list, err := h.svc.repo.ListWorkingHours(c.Request().Context(), id)
	if err != nil {
		return response.Internal(c, "failed to list working hours")
	}
	return response.OK(c, "working hours retrieved", list)
}

type availableSlotsQuery struct {
	Date      string `query:"date" validate:"required"`
	ServiceID string `query:"service_id" validate:"required,uuid"`
}

func (h *Handler) GetAvailableSlots(c echo.Context) error {
	providerID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return response.BadRequest(c, "invalid provider id", nil)
	}
	q := new(availableSlotsQuery)
	if err := c.Bind(q); err != nil {
		return response.BadRequest(c, "invalid query", err.Error())
	}
	if err := c.Validate(q); err != nil {
		return response.BadRequest(c, "validation failed", err.Error())
	}
	serviceID, _ := uuid.Parse(q.ServiceID)
	date, err := time.Parse("2006-01-02", q.Date)
	if err != nil {
		return response.BadRequest(c, "invalid date format (YYYY-MM-DD)", nil)
	}
	start := date
	end := date.Add(24 * time.Hour)
	slots, err := h.svc.GetAvailableSlots(c.Request().Context(), providerID, serviceID, start, end)
	if err != nil {
		return response.Internal(c, "failed to compute slots")
	}
	return response.OK(c, "Available slots retrieved successfully", map[string]interface{}{
		"date":     q.Date,
		"timezone": "UTC",
		"slots":    slots,
	})
}

type blockedSlotRequest struct {
	StartTime time.Time `json:"start_time" validate:"required"`
	EndTime   time.Time `json:"end_time" validate:"required"`
	Reason    string    `json:"reason"`
}

func (h *Handler) BlockSlot(c echo.Context) error {
	providerID, _ := uuid.Parse(c.Get(middleware.ContextUserID).(string))
	var req blockedSlotRequest
	if err := c.Bind(&req); err != nil {
		return response.BadRequest(c, "invalid request body", err.Error())
	}
	if err := c.Validate(req); err != nil {
		return response.BadRequest(c, "validation failed", err.Error())
	}
	bs := &BlockedSlot{ProviderID: providerID, StartTime: req.StartTime, EndTime: req.EndTime, Reason: req.Reason}
	if err := h.svc.repo.CreateBlockedSlot(c.Request().Context(), bs); err != nil {
		return response.Internal(c, "failed to block slot")
	}
	return response.Created(c, "slot blocked", bs)
}

func (h *Handler) UnblockSlot(c echo.Context) error {
	providerID, _ := uuid.Parse(c.Get(middleware.ContextUserID).(string))
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return response.BadRequest(c, "invalid blocked slot id", nil)
	}
	if err := h.svc.repo.DeleteBlockedSlot(c.Request().Context(), providerID, id); err != nil {
		return response.Internal(c, "failed to unblock slot")
	}
	return response.OK(c, "slot unblocked", nil)
}