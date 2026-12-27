package provider

import (
	"time"

	"github.com/google/uuid"
)

type Provider struct {
	ID           uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	UserID       uuid.UUID `gorm:"type:uuid;uniqueIndex;not null" json:"user_id"`
	BusinessName string    `gorm:"size:255;not null" json:"business_name"`
	Bio          string    `gorm:"type:text" json:"bio"`
	Phone        string    `gorm:"size:30" json:"phone"`
	Timezone     string    `gorm:"size:100;default:Asia/Dhaka" json:"timezone"`
	IsApproved   bool      `gorm:"default:false" json:"is_approved"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

func (Provider) TableName() string { return "providers" }

func (p *Provider) GetTimezone() string {
	if p.Timezone == "" {
		return "UTC"
	}
	return p.Timezone
}