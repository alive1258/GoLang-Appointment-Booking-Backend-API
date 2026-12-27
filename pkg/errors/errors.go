package errors

import "errors"

var (
    ErrNotFound          = errors.New("resource not found")
    ErrUnauthorized      = errors.New("unauthorized")
    ErrForbidden         = errors.New("forbidden")
    ErrConflict          = errors.New("conflict")
    ErrBadRequest        = errors.New("bad request")
    ErrInvalidCredential = errors.New("invalid credentials")
    ErrDoubleBooking     = errors.New("appointment slot already booked")
    ErrInvalidTransition = errors.New("invalid appointment status transition")
    ErrSlotUnavailable   = errors.New("selected slot is not available")
)