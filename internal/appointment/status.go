package appointment

import "appointment-booking-api/pkg/errors"

const (
    StatusPending   = "PENDING"
    StatusConfirmed = "CONFIRMED"
    StatusCompleted = "COMPLETED"
    StatusCancelled = "CANCELLED"
    StatusRejected  = "REJECTED"
    StatusNoShow    = "NO_SHOW"
)

var validTransitions = map[string][]string{
    StatusPending:   {StatusConfirmed, StatusRejected, StatusCancelled},
    StatusConfirmed: {StatusCompleted, StatusCancelled, StatusNoShow},
    StatusCompleted: {},
    StatusCancelled: {},
    StatusRejected:  {},
    StatusNoShow:    {},
}

func IsValidTransition(from, to string) bool {
    for _, allowed := range validTransitions[from] {
        if allowed == to {
            return true
        }
    }
    return false
}

func ValidateTransition(from, to string) error {
    if !IsValidTransition(from, to) {
        return errors.ErrInvalidTransition
    }
    return nil
}