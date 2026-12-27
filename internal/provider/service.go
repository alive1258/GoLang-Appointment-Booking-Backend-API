package provider

import (
	"context"

	"github.com/google/uuid"

	"appointment-booking-api/pkg/errors"
)

type Service struct{ repo *Repository }

func NewService(repo *Repository) *Service { return &Service{repo: repo} }

func (s *Service) Create(ctx context.Context, userID uuid.UUID, businessName, bio, phone, timezone string) (*Provider, error) {
	if _, err := s.repo.FindByUserID(ctx, userID); err == nil {
		return nil, errors.ErrConflict
	}
	p := &Provider{
		UserID:       userID,
		BusinessName: businessName,
		Bio:          bio,
		Phone:        phone,
		Timezone:     timezone,
	}
	if p.Timezone == "" {
		p.Timezone = "Asia/Dhaka"
	}
	if err := s.repo.Create(ctx, p); err != nil {
		return nil, err
	}
	return p, nil
}

func (s *Service) FindByID(ctx context.Context, id uuid.UUID) (*Provider, error) {
	p, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, errors.ErrNotFound
	}
	return p, nil
}

func (s *Service) FindByUserID(ctx context.Context, userID uuid.UUID) (*Provider, error) {
	p, err := s.repo.FindByUserID(ctx, userID)
	if err != nil {
		return nil, errors.ErrNotFound
	}
	return p, nil
}

func (s *Service) List(ctx context.Context) ([]Provider, error) {
	return s.repo.List(ctx)
}

func (s *Service) Update(ctx context.Context, id uuid.UUID, businessName, bio, phone, timezone string) (*Provider, error) {
	p, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, errors.ErrNotFound
	}
	p.BusinessName = businessName
	p.Bio = bio
	p.Phone = phone
	p.Timezone = timezone
	if err := s.repo.Update(ctx, p); err != nil {
		return nil, err
	}
	return p, nil
}

func (s *Service) Approve(ctx context.Context, id uuid.UUID) error {
	return s.repo.Approve(ctx, id)
}