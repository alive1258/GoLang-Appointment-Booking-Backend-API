package dashboard

import (
	"context"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Service struct{ db *gorm.DB }

func NewService(db *gorm.DB) *Service { return &Service{db: db} }

type ProviderStats struct {
	TodayAppointments     int64 `json:"today_appointments"`
	UpcomingAppointments  int64 `json:"upcoming_appointments"`
	CompletedAppointments int64 `json:"completed_appointments"`
	CancelledAppointments int64 `json:"cancelled_appointments"`
}

func (s *Service) ProviderDashboard(ctx context.Context, providerID uuid.UUID) (*ProviderStats, error) {
	stats := &ProviderStats{}
	s.db.WithContext(ctx).Table("appointments").
		Where("provider_id = ? AND DATE(start_time) = CURRENT_DATE", providerID).
		Count(&stats.TodayAppointments)
	s.db.WithContext(ctx).Table("appointments").
		Where("provider_id = ? AND start_time > NOW() AND status IN ('PENDING','CONFIRMED')", providerID).
		Count(&stats.UpcomingAppointments)
	s.db.WithContext(ctx).Table("appointments").
		Where("provider_id = ? AND status = 'COMPLETED'", providerID).
		Count(&stats.CompletedAppointments)
	s.db.WithContext(ctx).Table("appointments").
		Where("provider_id = ? AND status = 'CANCELLED'", providerID).
		Count(&stats.CancelledAppointments)
	return stats, nil
}