package review

import (
	"context"

	"github.com/google/uuid"

	"appointment-booking-api/pkg/errors"
)

type Service struct{ repo *Repository }

func NewService(repo *Repository) *Service { return &Service{repo: repo} }

func (s *Service) Create(ctx context.Context, appointmentID, providerID, customerID uuid.UUID, rating int, comment string) (*Review, error) {
	if rating < 1 || rating > 5 {
		return nil, errors.ErrBadRequest
	}
	rev := &Review{
		AppointmentID: appointmentID,
		ProviderID:    providerID,
		CustomerID:    customerID,
		Rating:        rating,
		Comment:       comment,
	}
	if err := s.repo.Create(ctx, rev); err != nil {
		return nil, errors.ErrConflict
	}
	return rev, nil
}

func (s *Service) ListByProvider(ctx context.Context, providerID uuid.UUID) ([]Review, error) {
	return s.repo.ListByProvider(ctx, providerID)
}

func (s *Service) Average(ctx context.Context, providerID uuid.UUID) (float64, error) {
	return s.repo.Average(ctx, providerID)
}

func (s *Service) Update(ctx context.Context, id uuid.UUID, rating int, comment string) error {
	if rating < 1 || rating > 5 {
		return errors.ErrBadRequest
	}
	return s.repo.Update(ctx, id, rating, comment)
}

func (s *Service) Delete(ctx context.Context, id uuid.UUID) error {
	return s.repo.Delete(ctx, id)
}