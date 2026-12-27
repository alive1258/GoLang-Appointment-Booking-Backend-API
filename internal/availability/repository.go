package availability

import (
	"context"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Repository struct{ db *gorm.DB }

func NewRepository(db *gorm.DB) *Repository { return &Repository{db: db} }

func (r *Repository) ReplaceWorkingHours(ctx context.Context, providerID uuid.UUID, wh []WorkingHour) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("provider_id = ?", providerID).Delete(&WorkingHour{}).Error; err != nil {
			return err
		}
		for i := range wh {
			wh[i].ProviderID = providerID
		}
		return tx.Create(&wh).Error
	})
}

func (r *Repository) FindWorkingHoursByDay(ctx context.Context, providerID uuid.UUID, day int16) ([]WorkingHour, error) {
	var wh []WorkingHour
	err := r.db.WithContext(ctx).
		Where("provider_id = ? AND day_of_week = ? AND is_available = true", providerID, day).
		Find(&wh).Error
	return wh, err
}

func (r *Repository) ListWorkingHours(ctx context.Context, providerID uuid.UUID) ([]WorkingHour, error) {
	var wh []WorkingHour
	err := r.db.WithContext(ctx).Where("provider_id = ?", providerID).Order("day_of_week asc").Find(&wh).Error
	return wh, err
}

func (r *Repository) CreateBlockedSlot(ctx context.Context, bs *BlockedSlot) error {
	return r.db.WithContext(ctx).Create(bs).Error
}

func (r *Repository) DeleteBlockedSlot(ctx context.Context, providerID, id uuid.UUID) error {
	return r.db.WithContext(ctx).
		Where("provider_id = ? AND id = ?", providerID, id).
		Delete(&BlockedSlot{}).Error
}

func (r *Repository) FindBlockedSlotsInRange(ctx context.Context, providerID uuid.UUID, from, to time.Time) ([]BlockedSlot, error) {
	var list []BlockedSlot
	err := r.db.WithContext(ctx).
		Where("provider_id = ? AND start_time < ? AND end_time > ?", providerID, to, from).
		Find(&list).Error
	return list, err
}

func (r *Repository) FindAppointmentsInRange(ctx context.Context, providerID uuid.UUID, from, to time.Time) ([][2]time.Time, error) {
	type row struct {
		StartTime time.Time
		EndTime   time.Time
	}
	var rows []row
	err := r.db.WithContext(ctx).
		Table("appointments").
		Select("start_time, end_time").
		Where("provider_id = ? AND status IN ('PENDING','CONFIRMED') AND start_time < ? AND end_time > ?", providerID, to, from).
		Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	res := make([][2]time.Time, 0, len(rows))
	for _, x := range rows {
		res = append(res, [2]time.Time{x.StartTime, x.EndTime})
	}
	return res, nil
}

func (r *Repository) CreateException(ctx context.Context, ex *AvailabilityException) error {
	return r.db.WithContext(ctx).Create(ex).Error
}