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

type Service struct {
    repo         *Repository
    avSvc        *availability.Service
    serviceSvc   interface {
        FindByID(ctx context.Context, id uuid.UUID) (*serviceModel.Service, error)
    }
    providerSvc  interface {
        FindByID(ctx context.Context, id uuid.UUID) (interface{ GetTimezone() string }, error)
    }
}

func NewService(
    repo *Repository,
    avSvc *availability.Service,
    svcSvc interface {
        FindByID(ctx context.Context, id uuid.UUID) (*serviceModel.Service, error)
    },
    providerSvc interface {
        FindByID(ctx context.Context, id uuid.UUID) (interface{ GetTimezone() string }, error)
    },
) *Service {
    return &Service{repo: repo, avSvc: avSvc, serviceSvc: svcSvc, providerSvc: providerSvc}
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

    svc, err := s.serviceSvc.FindByID(ctx, serviceID)
    if err != nil {
        return nil, errors.ErrNotFound
    }
    if svc.ProviderID != providerID {
        return nil, errors.ErrBadRequest
    }

    // Layer 1: validate slot fits in working hours & is not blocked
    // (availability check)
    start := req.StartTime.UTC()
    end := start.Add(time.Duration(svc.DurationMinutes) * time.Minute)

    // Check availability in the provider timezone.
    providerInfo, err := s.providerSvc.FindByID(ctx, providerID)
    if err != nil {
        return nil, errors.ErrNotFound
    }
    tzName := "UTC"
    if p, ok := providerInfo.(interface{ GetTimezone() string }); ok {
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
    slotFound := false
    for _, slot := range slots {
        if slot.StartTime.Equal(start) && slot.Available {
            slotFound = true
            break
        }
    }
    if !slotFound {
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

    if err := s.repo.CreateAppointment(ctx, appt); err != nil {
        // Map PostgreSQL exclusion violation (23P01) to 409.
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