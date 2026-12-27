package availability

import (
	"context"
	"time"

	"github.com/google/uuid"

	"appointment-booking-api/internal/service"
)

type Service struct {
    repo       *Repository
    serviceSvc interface {
        FindByID(ctx context.Context, id uuid.UUID) (*service.Service, error)
    }
}

func NewService(repo *Repository, svcSvc interface {
    FindByID(ctx context.Context, id uuid.UUID) (*service.Service, error)
}) *Service {
    return &Service{repo: repo, serviceSvc: svcSvc}
}

// GetAvailableSlots returns slots for a given provider, date and service.
// The provider timezone must be applied by the caller; this function
// expects `dateStart` and `dateEnd` already in the provider's location.
func (s *Service) GetAvailableSlots(
    ctx context.Context,
    providerID, serviceID uuid.UUID,
    dateStart, dateEnd time.Time,
) ([]Slot, error) {
    svc, err := s.serviceSvc.FindByID(ctx, serviceID)
    if err != nil {
        return nil, err
    }

    day := int16(dateStart.Weekday())
    whs, err := s.repo.FindWorkingHoursByDay(ctx, providerID, day)
    if err != nil {
        return nil, err
    }

    // collect occupied intervals: appointments + blocked slots
    occupied, err := s.repo.FindAppointmentsInRange(ctx, providerID, dateStart, dateEnd)
    if err != nil {
        return nil, err
    }
    blocked, err := s.repo.FindBlockedSlotsInRange(ctx, providerID, dateStart, dateEnd)
    if err != nil {
        return nil, err
    }
    for _, b := range blocked {
        occupied = append(occupied, [2]time.Time{b.StartTime, b.EndTime})
    }

    var allSlots []Slot
    for _, wh := range whs {
        dayStart, err1 := combineDateTime(dateStart, wh.StartTime)
        dayEnd, err2 := combineDateTime(dateStart, wh.EndTime)
        if err1 != nil || err2 != nil {
            continue
        }
        slots := GenerateSlots(dayStart, dayEnd, svc.DurationMinutes, svc.BufferMinutes, occupied)
        allSlots = append(allSlots, slots...)
    }
    return allSlots, nil
}

func combineDateTime(day time.Time, timeStr string) (time.Time, error) {
    parsed, err := time.Parse("15:04", timeStr)
    if err != nil {
        // try 15:04:05
        parsed, err = time.Parse("15:04:05", timeStr)
        if err != nil {
            return time.Time{}, err
        }
    }
    return time.Date(day.Year(), day.Month(), day.Day(), parsed.Hour(), parsed.Minute(), 0, 0, day.Location()), nil
}