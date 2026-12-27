package availability

import (
	"context"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Repository struct {
    db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository {
    return &Repository{db: db}
}

func (r *Repository) CreateWorkingHours(ctx context.Context, wh []WorkingHour) error {
    return r.db.WithContext(ctx).Create(&wh).Error
}

func (r *Repository) DeleteWorkingHours(ctx context.Context, providerID uuid.UUID) error {
    return r.db.WithContext(ctx).Where("provider_id = ?", providerID).Delete(&WorkingHour{}).Error
}

func (r *Repository) FindWorkingHoursByDay(ctx context.Context, providerID uuid.UUID, day int16) ([]WorkingHour, error) {
    var wh []WorkingHour
    err := r.db.WithContext(ctx).
        Where("provider_id = ? AND day_of_week = ? AND is_available = true", providerID, day).
        Find(&wh).Error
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
    type apptRow struct {
        StartTime time.Time
        EndTime   time.Time
    }
    var rows []apptRow
    err := r.db.WithContext(ctx).
        Table("appointments").
        Select("start_time, end_time").
        Where("provider_id = ? AND status IN ('PENDING','CONFIRMED') AND start_time < ? AND end_time > ?", providerID, to, from).
        Scan(&rows).Error
    if err != nil {
        return nil, err
    }
    res := make([][2]time.Time, 0, len(rows))
    for _, row := range rows {
        res = append(res, [2]time.Time{row.StartTime, row.EndTime})
    }
    return res, nil
}

func (r *Repository) CreateException(ctx context.Context, ex *AvailabilityException) error {
    return r.db.WithContext(ctx).Create(ex).Error
}