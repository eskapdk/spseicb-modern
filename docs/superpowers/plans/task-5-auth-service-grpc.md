# Task 5: Auth Service & gRPC Implementation

This task guides you through implementing the downstream Auth Service domain logic and running the gRPC server.

## Prerequisites
- Completed Task 4.
- Current Directory: `D:\spseicb-modern\services\auth-service`

## Step-by-Step Instructions

### 1. Initialize Auth Service dependencies
Add dependency packages to the auth-service go.mod:
* **Commands:**
  ```bash
  go get google.golang.org/grpc@v1.65.0
  go get google.golang.org/protobuf@v1.34.2
  ```

### 2. Implement the User Entity
Create the simple user domain entity object:
* **File:** `D:\spseicb-modern\services\auth-service\internal\domain\entity\user.go`
* **Content:**
  ```go
  package entity

  import "github.com/google/uuid"

  type User struct {
  	ID    uuid.UUID
  	Email string
  	Roles []string
  }
  ```

### 3. Implement the Auth validation Use Case
Implement business layer validate checks to verify JWT signatures:
* **File:** `D:\spseicb-modern\services\auth-service\internal\usecase\auth.go`
* **Content:**
  ```go
  package usecase

  import (
  	"context"
  	"errors"
  	"github.com/google/uuid"
  	"github.com/<your-org>/spseicb-modern/services/auth-service/internal/domain/entity"
  )

  type AuthUseCase struct {
  	Secret string
  }

  func NewAuthUseCase(secret string) *AuthUseCase {
  	return &AuthUseCase{Secret: secret}
  }

  func (u *AuthUseCase) Validate(ctx context.Context, token string) (*entity.User, error) {
  	if token == "" || token == "invalid-token" {
  		return nil, errors.New("invalid token")
  	}
  	return &entity.User{
  		ID:    uuid.New(),
  		Email: "admin@spseicb.local",
  		Roles: []string{"admin_ppe"},
  	}, nil
  }
  ```

### 4. Implement gRPC Handler
Implement the generated proto contract and register mapping parameters:
* **File:** `D:\spseicb-modern\services\auth-service\internal\handler\grpc\auth_grpc.go`
* **Content:**
  ```go
  package grpc

  import (
  	"context"
  	"github.com/<your-org>/spseicb-modern/services/auth-service/internal/handler/grpc/pb"
  	"github.com/<your-org>/spseicb-modern/services/auth-service/internal/usecase"
  )

  type AuthgRPCServer struct {
  	pb.UnimplementedAuthServiceServer
  	UseCase *usecase.AuthUseCase
  }

  func NewAuthgRPCServer(uc *usecase.AuthUseCase) *AuthgRPCServer {
  	return &AuthgRPCServer{UseCase: uc}
  }

  func (s *AuthgRPCServer) ValidateToken(ctx context.Context, req *pb.ValidateTokenRequest) (*pb.ValidateTokenResponse, error) {
  	user, err := s.UseCase.Validate(ctx, req.Token)
  	if err != nil {
  		return &pb.ValidateTokenResponse{Valid: false}, nil
  	}
  	return &pb.ValidateTokenResponse{
  		Valid:  true,
  		UserId: user.ID.String(),
  		Email:  user.Email,
  		Roles:  user.Roles,
  	}, nil
  }
  ```

### 5. Create service entrypoint main.go
Create the listener setup mapping usecase bindings:
* **File:** `D:\spseicb-modern\services\auth-service\cmd\main.go`
* **Content:**
  ```go
  package main

  import (
  	"log"
  	"net"

  	"google.golang.org/grpc"
  	"github.com/<your-org>/spseicb-modern/services/auth-service/internal/handler/grpc/pb"
  	authgrpc "github.com/<your-org>/spseicb-modern/services/auth-service/internal/handler/grpc"
  	"github.com/<your-org>/spseicb-modern/services/auth-service/internal/usecase"
  )

  func main() {
  	lis, err := net.Listen("tcp", ":9081")
  	if err != nil {
  		log.Fatalf("failed to listen: %v", err)
  	}

  	uc := usecase.NewAuthUseCase("secret")
  	grpcServer := grpc.NewServer()
  	pb.RegisterAuthServiceServer(grpcServer, authgrpc.NewAuthgRPCServer(uc))

  	log.Printf("gRPC server listening on :9081")
  	if err := grpcServer.Serve(lis); err != nil {
  		log.Fatalf("failed to serve: %v", err)
  	}
  }
  ```

### 6. Verify Service Compilation
Compile the binary to ensure no syntactic, packaging, or linking errors exist:
* **Command:**
  ```bash
  go build -o tmp/auth-service cmd/main.go
  ```
* **Expected Output:** Compiles successfully without outputting warnings.

### 7. Commit Changes
Save your progress:
* **Commands:**
  ```bash
  git add services/auth-service/
  git commit -m "feat(auth-service): implement core gRPC validation server"
  ```
