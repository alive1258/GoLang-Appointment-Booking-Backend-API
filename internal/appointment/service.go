package availability

import (
	"context"
	"time"

	"github.com/google/uuid"
)

type ServiceFinder interface {
	FindByID(ctx context.Context, id uuid.UUID) (*ServiceInfo, error)
}

type ServiceInfo struct {
	DurationMinutes int
	BufferMinutes   int
}

type Service struct {
	repo     *Repository
	provider interface {
		FindByID(ctx context.Context, id uuid.UUID) (interface{ GetTimezone() string }, error)
	}
	serviceFinder ServiceFinder
}

func NewService(
	repo *Repository,
	prov interface {
		FindByID(ctx context.Context, id uuid.UUID) (interface{ GetTimezone() string }, error)
	},
	sf ServiceFinder,
) *Service {
	return &Service{repo: repo, provider: prov, serviceFinder: sf}
}

func (s *Service) GetAvailableSlots(
	ctx context.Context,
	providerID, serviceID uuid.UUID,
	dateStart, dateEnd time.Time,
) ([]Slot, error) {
	info, err := s.serviceFinder.FindByID(ctx, serviceID)
	if err != nil {
		return nil, err
	}

	day := int16(dateStart.Weekday())
	whs, err := s.repo.FindWorkingHoursByDay(ctx, providerID, day)
	if err != nil {
		return nil, err
	}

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

	var all []Slot
	for _, wh := range whs {
		ds, e1 := combineDateTime(dateStart, wh.StartTime)
		de, e2 := combineDateTime(dateStart, wh.EndTime)
		if e1 != nil || e2 != nil {
			continue
		}
		slots := GenerateSlots(ds, de, info.DurationMinutes, info.BufferMinutes, occupied)
		all = append(all, slots...)
	}
	return all, nil
}

func combineDateTime(day time.Time, timeStr string) (time.Time, error) {
	parsed, err := time.Parse("15:04", timeStr)
	if err != nil {
		parsed, err = time.Parse("15:04:05", timeStr)
		if err != nil {
			return time.Time{}, err
		}
	}
	return time.Date(day.Year(), day.Month(), day.Day(), parsed.Hour(), parsed.Minute(), 0, 0, day.Location()), nil
}