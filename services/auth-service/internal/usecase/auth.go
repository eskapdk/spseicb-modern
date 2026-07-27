// Package usecase carries the auth business rules. It depends on the domain
// layer only — no gin, no gorm, no grpc.
package usecase

import (
	"context"
	"errors"

	"github.com/google/uuid"

	"github.com/eskapdk/spseicb-modern/services/auth-service/internal/domain/entity"
)

// ErrInvalidToken is returned when an access token fails verification.
var ErrInvalidToken = errors.New("invalid token")

// AuthUseCase verifies access tokens and resolves them to a principal.
type AuthUseCase struct {
	secret string
}

// NewAuthUseCase builds the use case with the signing secret used to verify tokens.
func NewAuthUseCase(secret string) *AuthUseCase {
	return &AuthUseCase{secret: secret}
}

// Validate resolves an access token into the user it belongs to.
//
// The boilerplate ships a stub verifier: any non-empty token that is not the
// literal "invalid-token" is accepted. Replace this body with real JWT
// signature verification against u.secret once the user repository exists.
func (u *AuthUseCase) Validate(_ context.Context, token string) (*entity.User, error) {
	if token == "" || token == "invalid-token" {
		return nil, ErrInvalidToken
	}

	return &entity.User{
		ID:    uuid.New(),
		Email: "admin@spseicb.local",
		Roles: []string{"admin_ppe"},
	}, nil
}
