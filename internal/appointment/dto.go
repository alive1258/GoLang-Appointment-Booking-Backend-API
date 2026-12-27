package appointment

import "time"

type CreateAppointmentRequest struct {
    ProviderID string    `json:"provider_id" validate:"required,uuid"`
    ServiceID  string    `json:"service_id" validate:"required,uuid"`
    StartTime  time.Time `json:"start_time" validate:"required"`
    Notes      string    `json:"notes"`
}

type CreateAppointmentResponse struct {
    BookingReference string    `json:"booking_reference"`
    Status           string    `json:"status"`
    ProviderID       string    `json:"provider_id"`
    ServiceID        string    `json:"service_id"`
    StartTime        time.Time `json:"start_time"`
    EndTime          time.Time `json:"end_time"`
}

type RescheduleRequest struct {
    StartTime time.Time `json:"start_time" validate:"required"`
}