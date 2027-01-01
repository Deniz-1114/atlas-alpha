package shared

import "errors"

// Sentinel errors used across the domain.
var (
	ErrNotFound          = errors.New("not found")
	ErrAlreadyExists     = errors.New("already exists")
	ErrInvalidInput      = errors.New("invalid input")
	ErrUnauthorized      = errors.New("unauthorized")
	ErrForbidden         = errors.New("forbidden")
	ErrInternal          = errors.New("internal error")
	ErrProviderUnavailable = errors.New("provider unavailable")
	ErrStreamUnavailable = errors.New("stream unavailable")
)