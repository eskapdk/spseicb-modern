// Package grpc exposes the auth use cases over the gRPC contract defined in
// proto/auth/auth.proto. Handlers validate input and delegate; they never carry
// business logic themselves.
package grpc

import (
	"context"

	authpb "github.com/eskapdk/spseicb-modern/proto/gen/auth"
	"github.com/eskapdk/spseicb-modern/services/auth-service/internal/usecase"
)

// AuthServer implements the generated AuthService gRPC contract.
type AuthServer struct {
	authpb.UnimplementedAuthServiceServer
	useCase *usecase.AuthUseCase
}

// NewAuthServer wires the gRPC handler to its use case.
func NewAuthServer(uc *usecase.AuthUseCase) *AuthServer {
	return &AuthServer{useCase: uc}
}

// ValidateToken reports whether an access token is valid and, when it is,
// returns the identity behind it. A rejected token is not a transport error:
// it comes back as valid=false so the gateway can answer 401 without unwrapping
// a gRPC status.
func (s *AuthServer) ValidateToken(
	ctx context.Context,
	req *authpb.ValidateTokenRequest,
) (*authpb.ValidateTokenResponse, error) {
	user, err := s.useCase.Validate(ctx, req.GetToken())
	if err != nil {
		return &authpb.ValidateTokenResponse{Valid: false}, nil
	}

	return &authpb.ValidateTokenResponse{
		Valid:  true,
		UserId: user.ID.String(),
		Email:  user.Email,
		Roles:  user.Roles,
	}, nil
}
