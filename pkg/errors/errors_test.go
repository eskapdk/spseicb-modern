package errors

import (
	"errors"
	"net/http"
	"testing"
)

func TestAppError_Error_ReturnsMessage(t *testing.T) {
	err := NewNotFoundError("user not found")
	if err.Error() != "user not found" {
		t.Fatalf("Error() = %q, want %q", err.Error(), "user not found")
	}
}

func TestAppError_ConstructorsMapToStatusAndCode(t *testing.T) {
	tests := []struct {
		name       string
		err        *AppError
		wantStatus int
		wantCode   ErrorCode
	}{
		{"not found", NewNotFoundError("m"), http.StatusNotFound, ErrCodeNotFound},
		{"unauthorized", NewUnauthorizedError("m"), http.StatusUnauthorized, ErrCodeUnauthorized},
		{"forbidden", NewForbiddenError("m"), http.StatusForbidden, ErrCodeForbidden},
		{"validation", NewValidationError("m", nil), http.StatusBadRequest, ErrCodeValidation},
		{"conflict", NewConflictError("m"), http.StatusConflict, ErrCodeConflict},
		{"internal", NewInternalError("m"), http.StatusInternalServerError, ErrCodeInternal},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.err.Status != tt.wantStatus {
				t.Errorf("Status = %d, want %d", tt.err.Status, tt.wantStatus)
			}
			if tt.err.Code != tt.wantCode {
				t.Errorf("Code = %q, want %q", tt.err.Code, tt.wantCode)
			}
		})
	}
}

func TestNewValidationError_CarriesDetails(t *testing.T) {
	details := []map[string]string{{"field": "email", "message": "must be valid"}}
	err := NewValidationError("invalid payload", details)

	if err.Details == nil {
		t.Fatal("Details = nil, want the field breakdown to be preserved")
	}
}

func TestAppError_IsUnwrappableByErrorsAs(t *testing.T) {
	var wrapped error = NewConflictError("email already registered")

	var appErr *AppError
	if !errors.As(wrapped, &appErr) {
		t.Fatal("errors.As failed to unwrap *AppError")
	}
	if appErr.Code != ErrCodeConflict {
		t.Errorf("Code = %q, want %q", appErr.Code, ErrCodeConflict)
	}
}
