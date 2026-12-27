package appointment

import (
	"time"

	"github.com/google/uuid"
)

type Appointment struct {
    ID               uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
    BookingReference string    `gorm:"size:50;uniqueIndex;not null" json:"booking_reference"`
    CustomerID       uuid.UUID `gorm:"type:uuid;index;not null" json:"customer_id"`
    ProviderID       uuid.UUID `gorm:"type:uuid;index;not null" json:"provider_id"`
    ServiceID        uuid.UUID `gorm:"type:uuid;index;not null" json:"service_id"`
    StartTime        time.Time `gorm:"not null" json:"start_time"`
    EndTime          time.Time `gorm:"not null" json:"end_time"`
    Status           string    `gorm:"size:30;not null;default:PENDING" json:"status"`
    Notes            string    `gorm:"type:text" json:"notes"`
    Price            float64   `gorm:"type:numeric(12,2)" json:"price"`
    Currency         string    `gorm:"size:3" json:"currency"`
    CreatedAt        time.Time `json:"created_at"`
    UpdatedAt        time.Time `json:"updated_at"`
}

func (Appointment) TableName() string { return "appointments" }

type StatusHistory struct {
    ID            uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
    AppointmentID uuid.UUID `gorm:"type:uuid;index;not null"`
    OldStatus     string    `gorm:"size:30"`
    NewStatus     string    `gorm:"size:30;not null"`
    ChangedBy     uuid.UUID `gorm:"type:uuid"`
    CreatedAt     time.Time
}

func (StatusHistory) TableName() string { return "appointment_status_history" }