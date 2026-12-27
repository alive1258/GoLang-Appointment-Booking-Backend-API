package service

import (
	"context"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type ServiceManager struct {
    db *gorm.DB
}

func NewServiceManager(db *gorm.DB) *ServiceManager { return &ServiceManager{db: db} }

func (m *ServiceManager) FindByID(ctx context.Context, id uuid.UUID) (*Service, error) {
    var s Service
    err := m.db.WithContext(ctx).First(&s, "id = ?", id).Error
    return &s, err
}