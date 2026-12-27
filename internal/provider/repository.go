package provider

import (
	"context"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Repository struct{ db *gorm.DB }

func NewRepository(db *gorm.DB) *Repository { return &Repository{db: db} }

func (r *Repository) Create(ctx context.Context, p *Provider) error {
	return r.db.WithContext(ctx).Create(p).Error
}

func (r *Repository) FindByID(ctx context.Context, id uuid.UUID) (*Provider, error) {
	var p Provider
	err := r.db.WithContext(ctx).First(&p, "id = ?", id).Error
	return &p, err
}

func (r *Repository) FindByUserID(ctx context.Context, userID uuid.UUID) (*Provider, error) {
	var p Provider
	err := r.db.WithContext(ctx).First(&p, "user_id = ?", userID).Error
	return &p, err
}

func (r *Repository) List(ctx context.Context) ([]Provider, error) {
	var list []Provider
	err := r.db.WithContext(ctx).Find(&list).Error
	return list, err
}

func (r *Repository) Update(ctx context.Context, p *Provider) error {
	return r.db.WithContext(ctx).Save(p).Error
}

func (r *Repository) Approve(ctx context.Context, id uuid.UUID) error {
	return r.db.WithContext(ctx).Model(&Provider{}).Where("id = ?", id).Update("is_approved", true).Error
}