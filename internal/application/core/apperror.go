package core

import "fmt"

// ErrorType classifies application errors for consistent HTTP/gRPC mapping.
type ErrorType int

const (
	ErrorTypeValidation   ErrorType = iota + 1 // 400 Bad Request
	ErrorTypeNotFound                          // 404 Not Found
	ErrorTypeConflict                          // 409 Conflict
	ErrorTypeUnauthorized                      // 401 Unauthorized
	ErrorTypeForbidden                         // 403 Forbidden
	ErrorTypePersistence                       // 500 Internal Server Error
	ErrorTypeProvider                          // 502 Bad Gateway
	ErrorTypeSystem                            // 500 Internal Server Error
)

// AppError is a structured error with type, message, and optional cause.
type AppError struct {
	Type    ErrorType
	Message string
	Cause   error
}

func (e *AppError) Error() string {
	if e.Cause != nil {
		return fmt.Sprintf("%s: %v", e.Message, e.Cause)
	}
	return e.Message
}

func (e *AppError) Unwrap() error { return e.Cause }

// Constructor helpers.
func NewValidationError(msg string) *AppError {
	return &AppError{Type: ErrorTypeValidation, Message: msg}
}

func NewNotFoundError(msg string) *AppError {
	return &AppError{Type: ErrorTypeNotFound, Message: msg}
}

func NewConflictError(msg string) *AppError {
	return &AppError{Type: ErrorTypeConflict, Message: msg}
}

func NewUnauthorizedError(msg string) *AppError {
	return &AppError{Type: ErrorTypeUnauthorized, Message: msg}
}

func NewForbiddenError(msg string) *AppError {
	return &AppError{Type: ErrorTypeForbidden, Message: msg}
}

func NewPersistenceError(err error, msg string) *AppError {
	return &AppError{Type: ErrorTypePersistence, Message: msg, Cause: err}
}

func NewProviderError(err error, msg string) *AppError {
	return &AppError{Type: ErrorTypeProvider, Message: msg, Cause: err}
}

// StatusCode maps the error type to an HTTP status code.
func (e *AppError) StatusCode() int {
	switch e.Type {
	case ErrorTypeValidation:
		return 400
	case ErrorTypeNotFound:
		return 404
	case ErrorTypeConflict:
		return 409
	case ErrorTypeUnauthorized:
		return 401
	case ErrorTypeForbidden:
		return 403
	case ErrorTypeProvider:
		return 502
	default:
		return 500
	}
}