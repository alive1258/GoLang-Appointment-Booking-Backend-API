package admin

import (
	"context"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Service struct{ db *gorm.DB }

func NewService(db *gorm.DB) *Service { return &Service{db: db} }

type DashboardStats struct {
	TotalUsers     int64 `json:"total_users"`
	TotalProviders int64 `json:"total_providers"`
	TotalBookings  int64 `json:"total_bookings"`
	ActiveServices int64 `json:"active_services"`
}

func (s *Service) Dashboard(ctx context.Context) (*DashboardStats, error) {
	stats := &DashboardStats{}
	s.db.WithContext(ctx).Table("users").Count(&stats.TotalUsers)
	s.db.WithContext(ctx).Table("providers").Count(&stats.TotalProviders)
	s.db.WithContext(ctx).Table("appointments").Count(&stats.TotalBookings)
	s.db.WithContext(ctx).Table("services").Where("is_active = true").Count(&stats.ActiveServices)
	return stats, nil
}

func (s *Service) ApproveProvider(ctx context.Context, id uuid.UUID) error {
	return s.db.WithContext(ctx).Table("providers").Where("id = ?", id).Update("is_approved", true).Error
}

func (s *Service) SetUserStatus(ctx context.Context, id uuid.UUID, active bool) error {
	return s.db.WithContext(ctx).Table("users").Where("id = ?", id).Update("is_active", active).Error
}