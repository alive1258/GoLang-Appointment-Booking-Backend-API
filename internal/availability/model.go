package availability

import (
	"time"

	"github.com/google/uuid"
)

type WorkingHour struct {
    ID          uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
    ProviderID  uuid.UUID `gorm:"type:uuid;index;not null" json:"provider_id"`
    DayOfWeek   int16     `gorm:"not null" json:"day_of_week"` // 0=Sunday
    StartTime   string    `gorm:"type:time;not null" json:"start_time"`
    EndTime     string    `gorm:"type:time;not null" json:"end_time"`
    IsAvailable bool      `gorm:"default:true" json:"is_available"`
    CreatedAt   time.Time `json:"created_at"`
    UpdatedAt   time.Time `json:"updated_at"`
}

func (WorkingHour) TableName() string { return "working_hours" }

type BlockedSlot struct {
    ID         uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
    ProviderID uuid.UUID `gorm:"type:uuid;index;not null" json:"provider_id"`
    StartTime  time.Time `gorm:"not null" json:"start_time"`
    EndTime    time.Time `gorm:"not null" json:"end_time"`
    Reason     string    `gorm:"size:255" json:"reason"`
    CreatedAt  time.Time `json:"created_at"`
}

func (BlockedSlot) TableName() string { return "blocked_slots" }

type AvailabilityException struct {
    ID            uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
    ProviderID    uuid.UUID `gorm:"type:uuid;index;not null" json:"provider_id"`
    Date          time.Time `gorm:"type:date;not null" json:"date"`
    StartTime     string    `gorm:"type:time" json:"start_time"`
    EndTime       string    `gorm:"type:time" json:"end_time"`
    IsUnavailable bool      `gorm:"default:true" json:"is_unavailable"`
    Reason        string    `gorm:"size:255" json:"reason"`
    CreatedAt     time.Time `json:"created_at"`
}

func (AvailabilityException) TableName() string { return "availability_exceptions" }