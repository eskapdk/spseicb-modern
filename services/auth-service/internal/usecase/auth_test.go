package usecase

import (
	"context"
	"errors"
	"testing"
)

func TestAuthUseCase_ValidToken_ReturnsUser(t *testing.T) {
	uc := NewAuthUseCase("test-secret")

	user, err := uc.Validate(context.Background(), "any-valid-token")
	if err != nil {
		t.Fatalf("Validate() error = %v, want nil", err)
	}
	if user.Email == "" {
		t.Error("Email is empty, want the resolved principal")
	}
	if len(user.Roles) == 0 {
		t.Error("Roles is empty, want at least one role")
	}
}

func TestAuthUseCase_EmptyToken_ReturnsInvalidToken(t *testing.T) {
	uc := NewAuthUseCase("test-secret")

	_, err := uc.Validate(context.Background(), "")
	if !errors.Is(err, ErrInvalidToken) {
		t.Fatalf("Validate() error = %v, want ErrInvalidToken", err)
	}
}

func TestAuthUseCase_InvalidToken_ReturnsInvalidToken(t *testing.T) {
	uc := NewAuthUseCase("test-secret")

	_, err := uc.Validate(context.Background(), "invalid-token")
	if !errors.Is(err, ErrInvalidToken) {
		t.Fatalf("Validate() error = %v, want ErrInvalidToken", err)
	}
}

func TestAuthUseCase_ValidToken_IssuesDistinctIDs(t *testing.T) {
	uc := NewAuthUseCase("test-secret")

	first, err := uc.Validate(context.Background(), "token-a")
	if err != nil {
		t.Fatalf("Validate() error = %v", err)
	}
	second, err := uc.Validate(context.Background(), "token-b")
	if err != nil {
		t.Fatalf("Validate() error = %v", err)
	}

	if first.ID == second.ID {
		t.Error("IDs collide, want a distinct identifier per resolution")
	}
}
