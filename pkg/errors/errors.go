// Package errors defines the application error type shared by every service.
// Business code returns these instead of raw HTTP statuses; pkg/response is
// what translates them into the standard JSON envelope at the edge.
package errors

import "net/http"

// ErrorCode is the stable, machine-readable identifier clients switch on.
type ErrorCode string

const (
	ErrCodeNotFound     ErrorCode = "NOT_FOUND"
	ErrCodeUnauthorized ErrorCode = "UNAUTHORIZED"
	ErrCodeForbidden    ErrorCode = "FORBIDDEN"
	ErrCodeValidation   ErrorCode = "VALIDATION_ERROR"
	ErrCodeConflict     ErrorCode = "CONFLICT"
	ErrCodeInternal     ErrorCode = "INTERNAL_ERROR"
)

// AppError carries an HTTP-compatible context alongside the failure message.
type AppError struct {
	Code    ErrorCode   `json:"code"`
	Message string      `json:"message"`
	Status  int         `json:"-"`
	Details interface{} `json:"details,omitempty"`
}

func (e *AppError) Error() string {
	return e.Message
}

// NewNotFoundError reports a missing resource (HTTP 404).
func NewNotFoundError(msg string) *AppError {
	return &AppError{Code: ErrCodeNotFound, Message: msg, Status: http.StatusNotFound}
}

// NewUnauthorizedError reports a missing or invalid credential (HTTP 401).
func NewUnauthorizedError(msg string) *AppError {
	return &AppError{Code: ErrCodeUnauthorized, Message: msg, Status: http.StatusUnauthorized}
}

// NewForbiddenError reports an authenticated caller lacking permission (HTTP 403).
func NewForbiddenError(msg string) *AppError {
	return &AppError{Code: ErrCodeForbidden, Message: msg, Status: http.StatusForbidden}
}

// NewValidationError reports malformed input (HTTP 400). Details typically
// carries the per-field breakdown.
func NewValidationError(msg string, details interface{}) *AppError {
	return &AppError{
		Code:    ErrCodeValidation,
		Message: msg,
		Status:  http.StatusBadRequest,
		Details: details,
	}
}

// NewConflictError reports a state clash such as a duplicate email (HTTP 409).
func NewConflictError(msg string) *AppError {
	return &AppError{Code: ErrCodeConflict, Message: msg, Status: http.StatusConflict}
}

// NewInternalError reports an unexpected failure (HTTP 500). Keep the message
// generic — never leak internal details to clients.
func NewInternalError(msg string) *AppError {
	return &AppError{Code: ErrCodeInternal, Message: msg, Status: http.StatusInternalServerError}
}
