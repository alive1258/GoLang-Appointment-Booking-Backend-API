package appointment

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgconn"
	"gorm.io/gorm"

	"appointment-booking-api/internal/availability"
	serviceModel "appointment-booking-api/internal/service"
	"appointment-booking-api/pkg/errors"
	"appointment-booking-api/pkg/utils"
)

type ServiceInfoFinder interface {
	FindByID(ctx context.Context, id uuid.UUID) (*serviceModel.Service, error)
}

type ProviderFinder interface {
	FindByID(ctx context.Context, id uuid.UUID) (interface{ GetTimezone() string }, error)
}

type Service struct {
	repo     *Repository
	avSvc    *availability.Service
	svcSvc   ServiceInfoFinder
	provSvc  ProviderFinder
}

func NewService(repo *Repository, av *availability.Service, sf ServiceInfoFinder, pf ProviderFinder) *Service {
	return &Service{repo: repo, avSvc: av, svcSvc: sf, provSvc: pf}
}

func (s *Service) Create(ctx context.Context, customerID uuid.UUID, req CreateAppointmentRequest) (*CreateAppointmentResponse, error) {
	providerID, err := uuid.Parse(req.ProviderID)
	if err != nil {
		return nil, errors.ErrBadRequest
	}
	serviceID, err := uuid.Parse(req.ServiceID)
	if err != nil {
		return nil, errors.ErrBadRequest
	}
	svc, err := s.svcSvc.FindByID(ctx, serviceID)
	if err != nil {
		return nil, errors.ErrNotFound
	}
	if svc.ProviderID != providerID {
		return nil, errors.ErrBadRequest
	}

	start := req.StartTime.UTC()
	end := start.Add(time.Duration(svc.DurationMinutes) * time.Minute)

	prov, err := s.provSvc.FindByID(ctx, providerID)
	if err != nil {
		return nil, errors.ErrNotFound
	}
	tzName := "UTC"
	if p, ok := prov.(interface{ GetTimezone() string }); ok {
		tzName = p.GetTimezone()
	}
	loc, err := time.LoadLocation(tzName)
	if err != nil {
		loc = time.UTC
	}
	localStart := start.In(loc)
	dayStart := time.Date(localStart.Year(), localStart.Month(), localStart.Day(), 0, 0, 0, 0, loc)
	dayEnd := dayStart.Add(24 * time.Hour)

	slots, err := s.avSvc.GetAvailableSlots(ctx, providerID, serviceID, dayStart, dayEnd)
	if err != nil {
		return nil, err
	}
	found := false
	for _, slot := range slots {
		if slot.StartTime.Equal(start) && slot.Available {
			found = true
			break
		}
	}
	if !found {
		return nil, errors.ErrSlotUnavailable
	}

	appt := &Appointment{
		BookingReference: utils.GenerateBookingReference(),
		CustomerID:       customerID,
		ProviderID:       providerID,
		ServiceID:        serviceID,
		StartTime:        start,
		EndTime:          end,
		Status:           StatusPending,
		Notes:            req.Notes,
		Price:            svc.Price,
		Currency:         svc.Currency,
	}
	if err := s.repo.Create(ctx, appt); err != nil {
		if pgErr, ok := err.(*pgconn.PgError); ok && pgErr.Code == "23P01" {
			return nil, errors.ErrDoubleBooking
		}
		if err == gorm.ErrDuplicatedKey {
			return nil, errors.ErrDoubleBooking
		}
		return nil, err
	}
	return &CreateAppointmentResponse{
		BookingReference: appt.BookingReference,
		Status:           appt.Status,
		ProviderID:       appt.ProviderID.String(),
		ServiceID:        appt.ServiceID.String(),
		StartTime:        appt.StartTime,
		EndTime:          appt.EndTime,
	}, nil
}

func (s *Service) Cancel(ctx context.Context, userID uuid.UUID, appointmentID uuid.UUID, isProvider bool) error {
	appt, err := s.repo.FindByID(ctx, appointmentID)
	if err != nil {
		return errors.ErrNotFound
	}
	if !isProvider && appt.CustomerID != userID {
		return errors.ErrForbidden
	}
	if isProvider && appt.ProviderID != userID {
		return errors.ErrForbidden
	}
	if err := ValidateTransition(appt.Status, StatusCancelled); err != nil {
		return err
	}
	return s.repo.UpdateStatus(ctx, appointmentID, appt.Status, StatusCancelled, userID)
}

func (s *Service) Confirm(ctx context.Context, providerUserID uuid.UUID, appointmentID uuid.UUID) error {
	appt, err := s.repo.FindByID(ctx, appointmentID)
	if err != nil {
		return errors.ErrNotFound
	}
	if appt.ProviderID != providerUserID {
		return errors.ErrForbidden
	}
	if err := ValidateTransition(appt.Status, StatusConfirmed); err != nil {
		return err
	}
	return s.repo.UpdateStatus(ctx, appointmentID, appt.Status, StatusConfirmed, providerUserID)
}

func (s *Service) Complete(ctx context.Context, providerUserID uuid.UUID, appointmentID uuid.UUID) error {
	appt, err := s.repo.FindByID(ctx, appointmentID)
	if err != nil {
		return errors.ErrNotFound
	}
	if appt.ProviderID != providerUserID {
		return errors.ErrForbidden
	}
	if err := ValidateTransition(appt.Status, StatusCompleted); err != nil {
		return err
	}
	return s.repo.UpdateStatus(ctx, appointmentID, appt.Status, StatusCompleted, providerUserID)
}

func (s *Service) Reject(ctx context.Context, providerUserID uuid.UUID, appointmentID uuid.UUID) error {
	appt, err := s.repo.FindByID(ctx, appointmentID)
	if err != nil {
		return errors.ErrNotFound
	}
	if appt.ProviderID != providerUserID {
		return errors.ErrForbidden
	}
	if err := ValidateTransition(appt.Status, StatusRejected); err != nil {
		return err
	}
	return s.repo.UpdateStatus(ctx, appointmentID, appt.Status, StatusRejected, providerUserID)
}

func (s *Service) Reschedule(ctx context.Context, userID uuid.UUID, appointmentID uuid.UUID, newStart time.Time) error {
	appt, err := s.repo.FindByID(ctx, appointmentID)
	if err != nil {
		return errors.ErrNotFound
	}
	if appt.CustomerID != userID {
		return errors.ErrForbidden
	}
	if appt.Status != StatusPending && appt.Status != StatusConfirmed {
		return errors.ErrInvalidTransition
	}
	duration := appt.EndTime.Sub(appt.StartTime)
	return s.repo.Reschedule(ctx, appointmentID, newStart.UTC(), newStart.UTC().Add(duration), userID)
}