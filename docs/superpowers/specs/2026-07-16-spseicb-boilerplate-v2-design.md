# SPSE ICB Modern — Full-Stack Boilerplate Design Specification v2

**Date:** 2026-07-16
**Replaces:** [2026-07-09 design spec](file:///D:/spseicb-modern/docs/superpowers/specs/2026-07-09-spseicb-fullstack-boilerplate-design.md)
**Architecture:** Microservices + Shared Library + gRPC
**Stack:** Go 1.26 / React 19 + TanStack / PostgreSQL 16

---

## 1. Overview

### 1.1 Purpose

Production-ready fullstack boilerplate for re-engineering SPSE ICB (Sistem Pengadaan Secara Elektronik — International Competitive Bidding) from Java/Tapestry to Go + React TanStack. Designed so that every future module (Panitia, Rekanan, PPK, Evaluasi, etc.) can reuse the shared libraries without rebuilding infrastructure.

### 1.2 Scope — All 16 Foundation Components

| # | Component | Layer |
|---|---|---|
| 1 | JWT Authentication (access + refresh) | `pkg/auth` + `auth-service` |
| 2 | RBAC Authorization (14 SPSE roles) | `pkg/auth` + `auth-service` |
| 3 | Database layer (GORM + PostgreSQL) | `pkg/database` |
| 4 | Config management (Viper + `.env`) | `pkg/config` |
| 5 | Standard API response + error handling | `pkg/response` + `pkg/errors` |
| 6 | Structured logging (Zap + request ID) | `pkg/logger` |
| 7 | File upload/download service | `pkg/storage` |
| 8 | Email service (template-based SMTP) | `pkg/email` |
| 9 | PDF generation | `pkg/pdf` |
| 10 | Encryption (Blowfish/RSA/AES compat) | `pkg/crypto` |
| 11 | i18n (Indonesian + English) | `pkg/i18n` + `frontend/lib/i18n` |
| 12 | Pagination, sorting, filtering | `pkg/pagination` |
| 13 | Docker + Docker Compose + Makefile | `deployments/` |
| 14 | TanStack Router + Query + Table + Form | `frontend/` |
| 15 | shadcn/ui component library | `frontend/components/ui/` |
| 16 | Frontend auth flow (login/register/guard) | `frontend/features/auth/` |

### 1.3 Key Architecture Decisions

| Decision | Choice | Rationale |
|---|---|---|
| Backend architecture | Microservices | Scale independently, isolate failures, align with team domains |
| API Gateway | Go-based | Full control, custom auth middleware, request transformation |
| Inter-service comm | gRPC | Type-safe, fast, streaming support, codegen from proto |
| Database strategy | Database per service | Service isolation, independent schema evolution |
| ORM | GORM | Auto-migration, associations, hooks, team familiarity |
| Frontend framework | React 19 + TanStack | Modern, type-safe routing/query/table/form ecosystem |
| Shared code | `pkg/` Go module | Single import for all infrastructure, DRY across services |

---

## 2. Technology Stack

### 2.1 Backend

| Category | Technology | Version |
|---|---|---|
| Language | Go | 1.26+ |
| HTTP Framework | Gin | 1.10+ |
| ORM | GORM | 2.0+ |
| Database | PostgreSQL | 16 |
| Auth | golang-jwt/jwt | v5 |
| Config | Viper | 1.18+ |
| Logging | Zap | 1.28+ |
| gRPC | google.golang.org/grpc | 1.65+ |
| Proto | protobuf | v3 |
| Migration | golang-migrate | 4.17+ |
| Testing | Testify | 1.9+ |
| Crypto | Go stdlib + blowfish | - |
| Password | bcrypt | golang.org/x/crypto |
| Email | gomail | v2 |
| PDF | chromedp or wkhtmltopdf | - |
| Validation | go-playground/validator | v10 |
| Linting | golangci-lint | latest |

### 2.2 Frontend

| Category | Technology | Version |
|---|---|---|
| Runtime | React | 19 |
| Language | TypeScript | 5.5+ |
| Build | Vite | 6+ |
| Routing | @tanstack/react-router | latest |
| Server State | @tanstack/react-query | v5 |
| Tables | @tanstack/react-table | v8 |
| Forms | @tanstack/react-form | latest |
| Client State | Zustand | 5+ |
| Styling | TailwindCSS | 4+ |
| Components | shadcn/ui | latest |
| Validation | Zod | 3.23+ |
| HTTP | Axios | 1.7+ |
| i18n | react-i18next | latest |
| Testing | Vitest + React Testing Library | latest |
| Linting | ESLint + Prettier | latest |

### 2.3 Infrastructure

| Category | Technology |
|---|---|
| Containers | Docker + Docker Compose |
| CI/CD | GitHub Actions |
| DB Admin | pgAdmin 4 |
| Proto codegen | protoc + protoc-gen-go + protoc-gen-go-grpc |

---

## 3. Repository Structure

```
D:\spseicb-modern\
│
├── pkg/                                    # SHARED GO LIBRARY
│   ├── go.mod                              # module github.com/<your-org>/spseicb-modern/pkg
│   ├── auth/
│   │   ├── jwt.go                          # CreateToken, ValidateToken, RefreshToken
│   │   ├── middleware.go                   # Gin middleware: RequireAuth()
│   │   ├── rbac.go                         # RequireRole(), RequirePermission()
│   │   └── context.go                      # GetUserFromContext(), UserClaims struct
│   ├── config/
│   │   └── config.go                       # LoadConfig() via Viper
│   ├── database/
│   │   ├── postgres.go                     # NewPostgres() → *gorm.DB
│   │   ├── migration.go                    # RunMigrations() via golang-migrate
│   │   └── transaction.go                  # WithTransaction() helper
│   ├── response/
│   │   └── response.go                     # Success(), Error(), Paginated(), ValidationError()
│   ├── errors/
│   │   └── errors.go                       # AppError, NotFound, Unauthorized, Forbidden, etc.
│   ├── logger/
│   │   └── logger.go                       # New(), WithRequestID(), GinMiddleware()
│   ├── crypto/
│   │   ├── blowfish.go                     # Encrypt/Decrypt (legacy .rhs compat)
│   │   ├── rsa.go                          # GenerateKeyPair, Encrypt, Decrypt, Sign, Verify
│   │   ├── aes.go                          # AES-256-GCM Encrypt/Decrypt
│   │   └── hash.go                         # HashPassword, CheckPassword (bcrypt), SHA256
│   ├── email/
│   │   ├── sender.go                       # SMTPSender interface + implementation
│   │   └── template.go                     # RenderTemplate() with Go html/template
│   ├── storage/
│   │   ├── storage.go                      # Storage interface: Upload, Download, Delete, GetURL
│   │   ├── local.go                        # LocalStorage implementation
│   │   └── s3.go                           # S3Storage implementation (future)
│   ├── pdf/
│   │   └── generator.go                    # GeneratePDF(html) → []byte
│   ├── i18n/
│   │   ├── i18n.go                         # Translator: T(key, lang, args...)
│   │   ├── locales/id.json                 # Indonesian messages
│   │   └── locales/en.json                 # English messages
│   ├── pagination/
│   │   └── pagination.go                   # Parse(c) → Params, GORMScope(), Meta()
│   ├── validator/
│   │   └── validator.go                    # Custom rules + BindAndValidate(c, &req)
│   ├── middleware/
│   │   ├── cors.go                         # CORS with configurable origins
│   │   ├── ratelimit.go                    # Token bucket rate limiter
│   │   ├── requestid.go                    # X-Request-ID injection
│   │   └── recovery.go                     # Panic recovery + structured logging
│   ├── grpcclient/
│   │   └── dial.go                         # NewGRPCConn(addr) helper with retry/timeout
│   └── health/
│       └── health.go                       # HealthCheck handler (DB ping, service status)
│
├── proto/                                  # GRPC PROTO DEFINITIONS
│   ├── auth/
│   │   └── auth.proto                      # AuthService: ValidateToken, GetUserByID
│   └── common/
│       └── common.proto                    # Shared: Pagination, Timestamp, UUID
│
├── services/                               # MICROSERVICES
│   │
│   ├── _template/                          # SERVICE TEMPLATE (copy for new service)
│   │   ├── go.mod.tmpl
│   │   ├── Dockerfile
│   │   ├── Makefile
│   │   ├── .env.example
│   │   ├── cmd/
│   │   │   └── main.go
│   │   ├── internal/
│   │   │   ├── domain/
│   │   │   │   ├── entity/
│   │   │   │   └── repository/
│   │   │   ├── usecase/
│   │   │   ├── repository/
│   │   │   ├── handler/
│   │   │   │   ├── rest/
│   │   │   │   └── grpc/
│   │   │   └── dto/
│   │   ├── migrations/
│   │   └── config/
│   │       └── config.go
│   │
│   ├── gateway/                            # GO-BASED API GATEWAY (port 8080)
│   │   ├── go.mod
│   │   ├── Dockerfile
│   │   ├── cmd/main.go
│   │   ├── internal/
│   │   │   ├── proxy/
│   │   │   │   └── reverse_proxy.go
│   │   │   ├── middleware/
│   │   │   │   ├── auth.go
│   │   │   │   ├── ratelimit.go
│   │   │   │   ├── logging.go
│   │   │   │   └── cors.go
│   │   │   └── router/
│   │   │       └── router.go
│   │   └── config/
│   │       └── routes.yaml
│   │
│   └── auth-service/                       # AUTH + USER SERVICE (HTTP:8081, gRPC:9081)
│       ├── go.mod
│       ├── Dockerfile
│       ├── Makefile
│       ├── .env.example
│       ├── cmd/main.go
│       ├── internal/
│       │   ├── domain/entity/
│       │   │   ├── user.go
│       │   │   ├── role.go
│       │   │   └── permission.go
│       │   ├── domain/repository/
│       │   │   ├── user_repository.go
│       │   │   └── role_repository.go
│       │   ├── usecase/
│       │   │   ├── login.go
│       │   │   ├── register.go
│       │   │   ├── refresh_token.go
│       │   │   ├── manage_users.go
│       │   │   └── manage_roles.go
│       │   ├── repository/
│       │   │   ├── user_postgres.go
│       │   │   └── role_postgres.go
│       │   ├── handler/
│       │   │   ├── rest/
│       │   │   │   ├── auth_handler.go
│       │   │   │   ├── user_handler.go
│       │   │   │   └── router.go
│       │   │   └── grpc/
│       │   │       └── auth_grpc.go
│       │   └── dto/
│       │       ├── auth_request.go
│       │       └── auth_response.go
│       ├── migrations/
│       │   ├── 000001_create_users.up.sql
│       │   ├── 000001_create_users.down.sql
│       │   ├── 000002_create_roles_permissions.up.sql
│       │   ├── 000002_create_roles_permissions.down.sql
│       │   ├── 000003_seed_default_roles.up.sql
│       │   └── 000003_seed_default_roles.down.sql
│       └── config/
│           └── config.go
│
├── frontend/                               # REACT FRONTEND
│   ├── package.json
│   ├── vite.config.ts
│   ├── tsconfig.json
│   ├── tailwind.config.ts
│   ├── index.html
│   └── src/
│       ├── main.tsx
│       ├── app.tsx
│       ├── routeTree.gen.ts
│       ├── lib/
│       │   ├── api/
│       │   │   ├── client.ts
│       │   │   └── query-client.ts
│       │   ├── auth/
│       │   │   ├── auth-provider.tsx
│       │   │   ├── use-auth.ts
│       │   │   └── protected-route.tsx
│       │   ├── i18n/
│       │   │   ├── config.ts
│       │   │   ├── id.json
│       │   │   └── en.json
│       │   ├── hooks/
│       │   │   ├── use-pagination.ts
│       │   │   ├── use-debounce.ts
│       │   │   └── use-file-upload.ts
│       │   └── utils/
│       │       ├── cn.ts
│       │       ├── format.ts
│       │       └── download.ts
│       ├── components/
│       │   ├── ui/                         # shadcn/ui primitives
│       │   ├── layout/
│       │   │   ├── app-layout.tsx
│       │   │   ├── sidebar.tsx
│       │   │   ├── header.tsx
│       │   │   └── breadcrumb.tsx
│       │   ├── data/
│       │   │   ├── data-table.tsx
│       │   │   ├── data-table-pagination.tsx
│       │   │   ├── data-table-toolbar.tsx
│       │   │   └── data-table-column-header.tsx
│       │   └── form/
│       │       ├── form-field.tsx
│       │       ├── file-upload.tsx
│       │       └── date-picker.tsx
│       ├── features/
│       │   ├── auth/
│       │   │   ├── api/
│       │   │   ├── components/
│       │   │   └── schemas/
│       │   └── dashboard/
│       ├── routes/
│       │   ├── __root.tsx
│       │   ├── index.tsx
│       │   ├── login.tsx
│       │   ├── register.tsx
│       │   └── _authenticated/
│       │       ├── route.tsx
│       │       ├── dashboard.tsx
│       │       └── settings/index.tsx
│       └── types/
│           ├── api.ts
│           ├── auth.ts
│           └── table.ts
│
├── deployments/
│   ├── docker-compose.yml
│   ├── docker-compose.dev.yml
│   ├── docker-compose.prod.yml
│   └── dockerfiles/
│       ├── go-service.Dockerfile
│       └── frontend.Dockerfile
│
├── scripts/
│   ├── create-service.sh
│   ├── migrate-all.sh
│   ├── seed-data.sh
│   └── proto-gen.sh
│
├── docs/
├── .github/workflows/
│   ├── ci.yml
│   └── cd.yml
├── Makefile
├── .gitignore
└── README.md
```

---

## 4. gRPC Service Contracts

### 4.1 Auth Service Proto

```protobuf
// proto/auth/auth.proto
syntax = "proto3";
package auth;
option go_package = "github.com/<your-org>/spseicb-modern/proto/auth";

service AuthService {
  rpc ValidateToken(ValidateTokenRequest) returns (ValidateTokenResponse);
  rpc GetUserByID(GetUserByIDRequest) returns (UserResponse);
  rpc GetUserRoles(GetUserRolesRequest) returns (UserRolesResponse);
}

message ValidateTokenRequest { string token = 1; }
message ValidateTokenResponse {
  bool valid = 1;
  string user_id = 2;
  string email = 3;
  repeated string roles = 4;
}
message GetUserByIDRequest { string user_id = 1; }
message UserResponse {
  string id = 1;
  string email = 2;
  string full_name = 3;
  bool is_active = 4;
  repeated string roles = 5;
}
message GetUserRolesRequest { string user_id = 1; }
message UserRolesResponse {
  repeated string roles = 1;
  repeated string permissions = 2;
}
```

### 4.2 Common Types Proto

```protobuf
// proto/common/common.proto
syntax = "proto3";
package common;
option go_package = "github.com/<your-org>/spseicb-modern/proto/common";

message PaginationRequest {
  int32 page = 1; int32 limit = 2; string sort = 3; string order = 4;
}
message PaginationMeta {
  int32 page = 1; int32 limit = 2; int64 total = 3; int32 total_pages = 4;
}
```

### 4.3 Communication Flow

```
Client (React) ──HTTP──→ Gateway :8080 ──gRPC──→ Auth Service :9081 (validate token)
                              │
                              ├──HTTP proxy──→ Auth Service :8081
                              ├──HTTP proxy──→ Lelang Service :8082
                              └──HTTP proxy──→ Rekanan Service :8083
                                                    │
                                                    └──gRPC──→ Auth Service :9081 (get user info)
```

---

## 5. Gateway Detail

### 5.1 Declarative Route Config

```yaml
# services/gateway/config/routes.yaml
routes:
  - prefix: /api/v1/auth
    service: auth-service
    target: http://auth-service:8081
    public: true

  - prefix: /api/v1/users
    service: auth-service
    target: http://auth-service:8081
    roles: [admin_ppe, admin_agency]

  - prefix: /api/v1/lelang
    service: lelang-service
    target: http://lelang-service:8082
    roles: [panitia, ppk, rekanan, auditor, public]

  - prefix: /api/v1/rekanan
    service: rekanan-service
    target: http://rekanan-service:8083
    roles: [rekanan, verifikator, admin_agency]
```

### 5.2 Middleware Chain

```
Request → CORS → RequestID → RateLimit → Logger → AuthValidate(gRPC) → RBACCheck → ReverseProxy → Response
```

---

## 6. Database Per Service Schema

### 6.1 Isolation

| Service | Database | Owned Tables |
|---|---|---|
| auth-service | spseicb_auth | users, roles, permissions, user_roles, role_permissions, refresh_tokens |
| lelang-service | spseicb_lelang | (Phase 2) |
| rekanan-service | spseicb_rekanan | (Phase 2) |

### 6.2 Auth Service Migrations

#### 000001_create_users.up.sql
```sql
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

CREATE TABLE users (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    email VARCHAR(255) UNIQUE NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    full_name VARCHAR(255) NOT NULL,
    nip VARCHAR(50),
    phone VARCHAR(20),
    is_active BOOLEAN DEFAULT true,
    last_login_at TIMESTAMP,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP
);

CREATE INDEX idx_users_email ON users(email);
CREATE INDEX idx_users_deleted_at ON users(deleted_at);
```

#### 000002_create_roles_permissions.up.sql
```sql
CREATE TABLE roles (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    name VARCHAR(50) UNIQUE NOT NULL,
    display_name VARCHAR(100) NOT NULL,
    description TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE permissions (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    name VARCHAR(100) UNIQUE NOT NULL,
    resource VARCHAR(50) NOT NULL,
    action VARCHAR(50) NOT NULL,
    description TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE user_roles (
    user_id UUID REFERENCES users(id) ON DELETE CASCADE,
    role_id UUID REFERENCES roles(id) ON DELETE CASCADE,
    assigned_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (user_id, role_id)
);

CREATE TABLE role_permissions (
    role_id UUID REFERENCES roles(id) ON DELETE CASCADE,
    permission_id UUID REFERENCES permissions(id) ON DELETE CASCADE,
    PRIMARY KEY (role_id, permission_id)
);

CREATE TABLE refresh_tokens (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id UUID REFERENCES users(id) ON DELETE CASCADE,
    token_hash VARCHAR(255) NOT NULL,
    expires_at TIMESTAMP NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_refresh_tokens_user ON refresh_tokens(user_id);
CREATE INDEX idx_refresh_tokens_hash ON refresh_tokens(token_hash);
```

#### 000003_seed_default_roles.up.sql
```sql
INSERT INTO roles (name, display_name, description) VALUES
  ('admin_ppe',    'Admin PPE',                  'Administrator LPSE'),
  ('admin_agency', 'Admin Agency',               'Administrator Instansi'),
  ('panitia',      'Panitia Pengadaan',           'Panitia/Pokja Pemilihan'),
  ('ppk',          'Pejabat Pembuat Komitmen',    'PPK - mengelola kontrak'),
  ('rekanan',      'Penyedia/Vendor',             'Penyedia barang/jasa'),
  ('verifikator',  'Verifikator',                 'Verifikator pendaftaran penyedia'),
  ('auditor',      'Auditor',                     'Auditor pengadaan'),
  ('trainer',      'Trainer',                     'Trainer simulasi'),
  ('helpdesk',     'Helpdesk',                    'Helpdesk support'),
  ('panel',        'Panel Evaluasi',              'Anggota panel evaluasi'),
  ('public',       'Public',                      'Pengguna umum tanpa login');

INSERT INTO permissions (name, resource, action) VALUES
  ('user:read',       'user',      'read'),
  ('user:create',     'user',      'create'),
  ('user:update',     'user',      'update'),
  ('user:delete',     'user',      'delete'),
  ('role:manage',     'role',      'manage'),
  ('lelang:read',     'lelang',    'read'),
  ('lelang:create',   'lelang',    'create'),
  ('lelang:evaluate', 'lelang',    'evaluate'),
  ('lelang:approve',  'lelang',    'approve'),
  ('rekanan:read',    'rekanan',   'read'),
  ('rekanan:register','rekanan',   'register'),
  ('rekanan:verify',  'rekanan',   'verify'),
  ('report:view',     'report',    'view'),
  ('system:admin',    'system',    'admin');
```

---

## 7. Service Template Usage

```bash
./scripts/create-service.sh evaluasi-service 8084 9084
# Creates services/evaluasi-service/ from _template with correct ports and go.mod
```

Every service follows the same startup: Config → Logger → DB → Migrations → Wire DI → gRPC server → HTTP server → Graceful shutdown.

---

## 8. Frontend Reusable Patterns

### 8.1 DataTable (TanStack Table wrapper)

```tsx
<DataTable columns={columns} endpoint="/api/v1/lelang" searchPlaceholder="Cari paket..." />
```

### 8.2 Form (TanStack Form + Zod)

```tsx
const form = useForm({ validatorAdapter: zodValidator(), validators: { onSubmit: schema } })
```

### 8.3 API Hooks (TanStack Query)

```tsx
const login = useMutation({ mutationFn: (data) => api.post('/api/v1/auth/login', data) })
```

---

## 9. Docker Compose (Development)

```yaml
# deployments/docker-compose.dev.yml
services:
  postgres:
    image: postgres:16-alpine
    environment:
      POSTGRES_USER: postgres
      POSTGRES_PASSWORD: postgres
    ports: ["5432:5432"]
    volumes:
      - pg_data:/var/lib/postgresql/data
      - ./scripts/init-databases.sql:/docker-entrypoint-initdb.d/init.sql
    healthcheck:
      test: ["CMD-SHELL", "pg_isready -U postgres"]

  pgadmin:
    image: dpage/pgadmin4:latest
    environment:
      PGADMIN_DEFAULT_EMAIL: admin@spseicb.local
      PGADMIN_DEFAULT_PASSWORD: admin
    ports: ["5050:80"]

  gateway:
    build:
      context: .
      dockerfile: services/gateway/Dockerfile
    ports: ["8080:8080"]
    depends_on:
      auth-service: { condition: service_healthy }
    environment:
      - AUTH_SERVICE_GRPC_ADDR=auth-service:9081

  auth-service:
    build:
      context: .
      dockerfile: services/auth-service/Dockerfile
    ports: ["8081:8081", "9081:9081"]
    depends_on:
      postgres: { condition: service_healthy }
    environment:
      - DB_HOST=postgres
      - DB_PORT=5432
      - DB_NAME=spseicb_auth
      - DB_USER=postgres
      - DB_PASSWORD=postgres
      - JWT_SECRET=dev-secret-change-in-production
      - HTTP_PORT=8081
      - GRPC_PORT=9081
    healthcheck:
      test: ["CMD", "curl", "-f", "http://localhost:8081/health"]

  frontend:
    build:
      context: ./frontend
      dockerfile: ../deployments/dockerfiles/frontend.Dockerfile
      target: development
    ports: ["5173:5173"]
    volumes: ["./frontend/src:/app/src"]
    depends_on: [gateway]
    environment:
      - VITE_API_URL=http://localhost:8080

volumes:
  pg_data:
```

```sql
-- scripts/init-databases.sql
CREATE DATABASE spseicb_auth;
CREATE DATABASE spseicb_lelang;
CREATE DATABASE spseicb_rekanan;
```

---

## 10. Success Criteria

| Criteria | Verification |
|---|---|
| `make up` starts all | All containers healthy < 2 min |
| Auth end-to-end | Register → Login → Token → Protected route |
| gRPC works | Gateway validates token via gRPC |
| DB per service | Each service owns its database |
| Frontend renders | Login form + dashboard loads |
| DataTable works | Pagination + sorting + search |
| Tests pass | `make test` green |
| New service scaffold | `create-service.sh` produces working service |

---

**End of Design Specification v2**
