package review

import (
	"context"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Repository struct{ db *gorm.DB }

func NewRepository(db *gorm.DB) *Repository { return &Repository{db: db} }

func (r *Repository) Create(ctx context.Context, rev *Review) error {
	return r.db.WithContext(ctx).Create(rev).Error
}

func (r *Repository) ListByProvider(ctx context.Context, providerID uuid.UUID) ([]Review, error) {
	var list []Review
	err := r.db.WithContext(ctx).Where("provider_id = ?", providerID).Order("created_at desc").Find(&list).Error
	return list, err
}

func (r *Repository) Average(ctx context.Context, providerID uuid.UUID) (float64, error) {
	var avg float64
	err := r.db.WithContext(ctx).Model(&Review{}).
		Where("provider_id = ?", providerID).
		Select("COALESCE(AVG(rating), 0)").Scan(&avg).Error
	return avg, err
}

func (r *Repository) Update(ctx context.Context, id uuid.UUID, rating int, comment string) error {
	return r.db.WithContext(ctx).Model(&Review{}).
		Where("id = ?", id).
		Updates(map[string]interface{}{"rating": rating, "comment": comment}).Error
}

func (r *Repository) Delete(ctx context.Context, id uuid.UUID) error {
	return r.db.WithContext(ctx).Delete(&Review{}, "id = ?", id).Error
}