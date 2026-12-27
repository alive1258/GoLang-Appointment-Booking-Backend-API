package appointment

import (
	"context"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Repository struct{ db *gorm.DB }

func NewRepository(db *gorm.DB) *Repository { return &Repository{db: db} }

func (r *Repository) Create(ctx context.Context, a *Appointment) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(a).Error; err != nil {
			return err
		}
		return tx.Create(&StatusHistory{
			AppointmentID: a.ID,
			NewStatus:     a.Status,
			ChangedBy:     a.CustomerID,
		}).Error
	})
}

func (r *Repository) FindByID(ctx context.Context, id uuid.UUID) (*Appointment, error) {
	var a Appointment
	err := r.db.WithContext(ctx).First(&a, "id = ?", id).Error
	return &a, err
}

func (r *Repository) ListByCustomer(ctx context.Context, customerID uuid.UUID) ([]Appointment, error) {
	var list []Appointment
	err := r.db.WithContext(ctx).Where("customer_id = ?", customerID).Order("start_time desc").Find(&list).Error
	return list, err
}

func (r *Repository) ListByProvider(ctx context.Context, providerID uuid.UUID) ([]Appointment, error) {
	var list []Appointment
	err := r.db.WithContext(ctx).Where("provider_id = ?", providerID).Order("start_time desc").Find(&list).Error
	return list, err
}

func (r *Repository) UpdateStatus(ctx context.Context, id uuid.UUID, oldStatus, newStatus string, changedBy uuid.UUID) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&Appointment{}).Where("id = ?", id).Update("status", newStatus).Error; err != nil {
			return err
		}
		return tx.Create(&StatusHistory{
			AppointmentID: id,
			OldStatus:     oldStatus,
			NewStatus:     newStatus,
			ChangedBy:     changedBy,
		}).Error
	})
}

func (r *Repository) Reschedule(ctx context.Context, id uuid.UUID, newStart, newEnd time.Time, changedBy uuid.UUID) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&Appointment{}).Where("id = ?", id).
			Updates(map[string]interface{}{"start_time": newStart, "end_time": newEnd}).Error; err != nil {
			return err
		}
		return tx.Create(&StatusHistory{
			AppointmentID: id,
			OldStatus:     "RESCHEDULED",
			NewStatus:     "RESCHEDULED",
			ChangedBy:     changedBy,
		}).Error
	})
}

func (r *Repository) History(ctx context.Context, appointmentID uuid.UUID) ([]StatusHistory, error) {
	var list []StatusHistory
	err := r.db.WithContext(ctx).Where("appointment_id = ?", appointmentID).Order("created_at asc").Find(&list).Error
	return list, err
}