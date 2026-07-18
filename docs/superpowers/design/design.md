# SPSE ICB Modern — Fullstack Boilerplate Technical Design Document

This document defines the solution design, system architecture, component responsibilities, data models, error handling, and testing strategies for Phase 1 of the SPSE ICB Modern project.

---

## 1. Overview

### 1.1 Solution Approach
The SPSE ICB Modern boilerplate uses a **Mono-Repository with Multi-Service** structure. This setup keeps all code in a single repository for easy dependency management and local development orchestration, while enforcing strict microservice boundaries. 

Key architectural components:
1. **Shared Library (`pkg/`):** A single Go module containing infrastructure concerns (logging, standard API responses, database connection helpers, legacy crypto wrappers, validation, etc.). Services import this package to prevent code duplication (DRY principle).
2. **API Gateway (`gateway/`):** A lightweight Go application acting as the entry point. It handles client routing, rate limiting, and CORS. It intercepts incoming requests, queries the `auth-service` via high-performance gRPC to validate JWT tokens, and forwards the authenticated request to downstream services.
3. **Core Services (`services/`):** Independent business domain containers (e.g., `auth-service`). Each service maintains its own PostgreSQL database, running its migrations independently on startup.
4. **React SPA (`frontend/`):** Built with React 19, TypeScript, and Vite. It utilizes the TanStack ecosystem (Router, Query, Table, Form) to establish type-safe patterns for all pages and components.

### 1.2 Key Architectural Decisions

* **gRPC for Inter-Service Communication:** We use gRPC instead of HTTP REST for internal service-to-service calls. This provides strong API contracts via Protobuf, lower latency, and binary serialization.
* **Go-Based Gateway instead of Nginx:** A Go-based gateway allows dynamic routing config parsing, custom logging correlation with downstream request IDs, and native gRPC client integration for token validation.
* **Database-per-Service:** Each microservice has its own PostgreSQL database schema. No cross-service database queries are allowed. If one service needs data from another, it must query it via gRPC.

---

## 2. Architecture

### 2.1 System Structure

The following diagram shows the logical relationship and communication protocols between components.

```mermaid
graph TD
    Client[React Frontend] -->|HTTP REST /port 8080| Gateway[Go API Gateway]
    
    subgraph Services [Microservices Network]
        Gateway -->|gRPC /port 9081| AuthService[Auth Service]
        Gateway -->|HTTP Proxy /port 8081| AuthService
        Gateway -->|HTTP Proxy /port 8082| LelangService[Lelang Service]
    end
    
    subgraph Databases [Isolated Storage]
        AuthService -->|SQL| AuthDB[(PostgreSQL: spseicb_auth)]
        LelangService -->|SQL| LelangDB[(PostgreSQL: spseicb_lelang)]
    end

    classDef pkg fill:#f9f,stroke:#333,stroke-width:2px;
    classDef svc fill:#bbf,stroke:#333,stroke-width:2px;
    classDef db fill:#fbf,stroke:#333,stroke-width:2px;
    
    class Gateway,AuthService,LelangService svc;
    class AuthDB,LelangDB db;
```

### 2.2 Authentication Sequence

This sequence diagram illustrates how an authenticated request is processed.

```mermaid
sequenceDiagram
    autonumber
    actor Client as React Client
    participant GW as Go Gateway
    participant AuthSvc as Auth Service (gRPC)
    participant LelangSvc as Lelang Service

    Client->>GW: GET /api/v1/lelang (Authorization: Bearer <token>)
    Note over GW: Intercept Request
    GW->>AuthSvc: ValidateToken(ValidateTokenRequest{token})
    AuthSvc-->>GW: ValidateTokenResponse{valid: true, user_id: "...", roles: ["panitia"]}
    
    Note over GW: Inject headers:<br/>X-User-ID, X-User-Roles
    GW->>LelangSvc: GET /api/v1/lelang (forwarded request)
    Note over LelangSvc: Handle request & authorize roles
    LelangSvc-->>GW: HTTP 200 {success: true, data: [...]}
    GW-->>Client: HTTP 200 {success: true, data: [...]}
```

---

## 3. Components

### 3.1 Shared Library (`pkg/`) Core Interfaces

Consolidated interfaces implemented by the shared library to ensure infrastructure consistency.

```go
package storage

import "context"

// Storage defines the interface for storing, retrieving, and deleting uploaded files.
type Storage interface {
	Upload(ctx context.Context, bucket string, filename string, content []byte) (string, error)
	Download(ctx context.Context, bucket string, filename string) ([]byte, error)
	Delete(ctx context.Context, bucket string, filename string) error
	GetURL(ctx context.Context, bucket string, filename string) (string, error)
}
```

```go
package email

import "context"

// SMTPSender defines the contract for sending transactional emails.
type SMTPSender interface {
	Send(ctx context.Context, to []string, subject string, htmlBody string) error
	SendWithTemplate(ctx context.Context, to []string, subject string, templateName string, data interface{}) error
}
```

```go
package crypto

// Cipher defines compatible legacy and modern encryption routines.
type Cipher interface {
	Encrypt(plaintext []byte) ([]byte, error)
	Decrypt(ciphertext []byte) ([]byte, error)
}
```

### 3.2 Service Core Interfaces (Auth Service Example)

Following Clean Architecture, the domain layer defines interfaces which are implemented in infrastructure layers.

```go
package repository

import (
	"context"
	"github.com/google/uuid"
	"github.com/<your-org>/spseicb-modern/services/auth-service/internal/domain/entity"
)

// UserRepository handles user persistence.
type UserRepository interface {
	Create(ctx context.Context, user *entity.User) error
	FindByID(ctx context.Context, id uuid.UUID) (*entity.User, error)
	FindByEmail(ctx context.Context, email string) (*entity.User, error)
	Update(ctx context.Context, user *entity.User) error
	Delete(ctx context.Context, id uuid.UUID) error
}

// RoleRepository handles role-based authorization queries.
type RoleRepository interface {
	FindByName(ctx context.Context, name string) (*entity.Role, error)
	GetRolesByUserID(ctx context.Context, userID uuid.UUID) ([]entity.Role, error)
	AssignRole(ctx context.Context, userID uuid.UUID, roleID uuid.UUID) error
}
```

---

## 4. Data Models

To ensure strict validation on both ends, data models are defined using TypeScript with Zod validation on the frontend, and corresponding strongly-typed Go Structs on the backend.

### 4.1 Frontend Data Models (TypeScript & Zod)

```typescript
// frontend/src/types/auth.ts

export interface User {
  id: string;
  email: string;
  fullName: string;
  nip?: string;
  phone?: string;
  isActive: boolean;
  roles: string[];
  createdAt: string;
}

export interface LoginResponse {
  token: string;
  refreshToken: string;
  user: User;
}
```

```typescript
// frontend/src/lib/schemas/auth.schema.ts
import { z } from 'zod';

export const loginSchema = z.object({
  email: z.string()
    .min(1, 'Email is required')
    .email('Invalid email address format'),
  password: z.string()
    .min(8, 'Password must be at least 8 characters long')
    .regex(/[a-z]/, 'Password must contain at least one lowercase letter')
    .regex(/[A-Z]/, 'Password must contain at least one uppercase letter')
    .regex(/[0-9]/, 'Password must contain at least one number')
    .regex(/[^a-zA-Z0-9]/, 'Password must contain at least one special character'),
});

export const registerSchema = z.object({
  email: z.string().min(1, 'Email is required').email('Invalid email format'),
  password: z.string().min(8, 'Password must be at least 8 characters'),
  fullName: z.string().min(2, 'Full name must be at least 2 characters'),
  nip: z.string().optional().refine(val => !val || /^[0-9]{18}$/.test(val), {
    message: 'NIP must be exactly 18 digits long',
  }),
  phone: z.string().optional(),
});

export type LoginRequest = z.infer<typeof loginSchema>;
export type RegisterRequest = z.infer<typeof registerSchema>;
```

### 4.2 Backend Data Models (Go Entities)

```go
// services/auth-service/internal/domain/entity/user.go
package entity

import (
	"time"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type User struct {
	ID           uuid.UUID      `gorm:"type:uuid;primaryKey;default:uuid_generate_v4()"`
	Email        string         `gorm:"type:varchar(255);uniqueIndex;not null"`
	PasswordHash string         `gorm:"type:varchar(255);not null"`
	FullName     string         `gorm:"type:varchar(255);not null"`
	Nip          *string        `gorm:"type:varchar(50)"`
	Phone        *string        `gorm:"type:varchar(20)"`
	IsActive     bool           `gorm:"type:boolean;default:true"`
	LastLoginAt  *time.Time     `gorm:"type:timestamp"`
	CreatedAt    time.Time      `gorm:"type:timestamp;not null;default:CURRENT_TIMESTAMP"`
	UpdatedAt    time.Time      `gorm:"type:timestamp;not null;default:CURRENT_TIMESTAMP"`
	DeletedAt    gorm.DeletedAt `gorm:"index"` // Support soft-deletes
	Roles        []Role         `gorm:"many2many:user_roles;"`
}
```

---

## 5. Error Handling

### 5.1 Backend Error Types (`pkg/errors`)
We use custom application errors to represent different failure scenarios. This decouples business logic from HTTP statuses.

```go
package errors

import (
	"errors"
	"net/http"
)

type ErrorCode string

const (
	ErrCodeNotFound         ErrorCode = "NOT_FOUND"
	ErrCodeUnauthorized     ErrorCode = "UNAUTHORIZED"
	ErrCodeForbidden        ErrorCode = "FORBIDDEN"
	ErrCodeValidation       ErrorCode = "VALIDATION_ERROR"
	ErrCodeConflict         ErrorCode = "CONFLICT"
	ErrCodeInternal         ErrorCode = "INTERNAL_ERROR"
)

// AppError is the custom error structure carrying HTTP-compatible contexts.
type AppError struct {
	Code    ErrorCode   `json:"code"`
	Message string      `json:"message"`
	Status  int         `json:"-"`
	Details interface{} `json:"details,omitempty"`
}

func (e *AppError) Error() string {
	return e.Message
}

func NewNotFoundError(msg string) *AppError {
	return &AppError{Code: ErrCodeNotFound, Message: msg, Status: http.StatusNotFound}
}

func NewValidationError(msg string, details interface{}) *AppError {
	return &AppError{Code: ErrCodeValidation, Message: msg, Status: http.StatusBadRequest, Details: details}
}
```

### 5.2 Error Response Mapping

The `pkg/response` library automatically parses native and custom Go errors into the standardized JSON payload.

```go
package response

import (
	"errors"
	"net/http"
	"github.com/gin-gonic/gin"
	apperrors "github.com/<your-org>/spseicb-modern/pkg/errors"
)

type ErrorPayload struct {
	Code    string      `json:"code"`
	Message string      `json:"message"`
	Details interface{} `json:"details,omitempty"`
}

type Response struct {
	Success bool          `json:"success"`
	Data    interface{}   `json:"data,omitempty"`
	Message string        `json:"message,omitempty"`
	Error   *ErrorPayload `json:"error,omitempty"`
}

// Error formats any Go error into a standardized JSON response.
func Error(c *gin.Context, err error) {
	var appErr *apperrors.AppError
	if errors.As(err, &appErr) {
		c.JSON(appErr.Status, Response{
			Success: false,
			Error: &ErrorPayload{
				Code:    string(appErr.Code),
				Message: appErr.Message,
				Details: appErr.Details,
			},
		})
		return
	}

	// Default fallback for unexpected native errors (e.g. nil pointer, database connection failure)
	c.JSON(http.StatusInternalServerError, Response{
		Success: false,
		Error: &ErrorPayload{
			Code:    string(apperrors.ErrCodeInternal),
			Message: "An unexpected error occurred",
		},
	})
}
```

### 5.3 Recovery Strategy

Each service utilizes `pkg/middleware/recovery.go` to handle unexpected crashes safely.

1. **Panic Interception:** The middleware intercepts panic stack traces.
2. **Error Logging:** Logs stack trace details to a structured file through the `pkg/logger` package.
3. **Graceful HTTP Terminate:** Resolves the request by returning a standardized HTTP 500 error response to the API Gateway.
4. **Gateway Fallback:** The API Gateway translates internal service drops into clear gateway-level failures without exposing stack trace information.

---

## 6. Testing Strategy

### 6.1 Test Categories

```
┌──────────────────────────────────────────────────────────┐
│              1. UNIT TESTS (Fast, Isolated)              │
│  - Mocks Go repositories to test business rules (usecase)│
│  - Mocks DOM APIs and HTTP clients for React components   │
├──────────────────────────────────────────────────────────┤
│             2. INTEGRATION TESTS (Stateful)              │
│  - Testing DB layers (repository) with real PostgreSQL    │
│  - Tests transaction rollbacks per test run               │
├──────────────────────────────────────────────────────────┤
│             3. END-TO-END GATEWAY TESTS                  │
│  - Verifies full flow from Gateway HTTP to gRPC validate │
└──────────────────────────────────────────────────────────┘
```

### 6.2 Test Coverage Verification

To enforce standards, the CI pipeline checks code coverage targets during pull request validation:

* **Use Case Tests:** Tested with table-driven inputs using `stretchr/testify/mock`. Must exceed **80%** coverage.
* **Repository Tests:** Tested on local database containers (or a transient test PostgreSQL instance initialized with GORM automigration). Must exceed **70%** coverage.
* **Shared Lib (`pkg/`):** Unit testing required for parser, crypto, and helpers. Must exceed **80%** coverage.

---

**End of Technical Design Document**
