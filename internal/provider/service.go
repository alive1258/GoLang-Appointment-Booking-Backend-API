package provider

import (
	"context"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Service struct {
    db *gorm.DB
}

func NewService(db *gorm.DB) *Service { return &Service{db: db} }

func (s *Service) FindByID(ctx context.Context, id uuid.UUID) (*Provider, error) {
    var p Provider
    err := s.db.WithContext(ctx).First(&p, "id = ?", id).Error
    return &p, err
}

// GetTimezone satisfies the interface expected by appointment.Service.
func (p *Provider) GetTimezone() string {
    if p.Timezone == "" {
        return "UTC"
    }
    return p.Timezone
}