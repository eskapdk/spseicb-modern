# SPSEICB Backend API

Golang REST API with Clean Architecture.

## Architecture

Following Clean Architecture (Uncle Bob):

```bash
internal/
├── domain/      # Layer 1: Entities & Repository Interfaces
├── usecase/     # Layer 2: Business Logic
├── repository/  # Layer 3: Data Access Implementations
├── handler/     # Layer 3: HTTP Handlers
└── infrastructure/ # Layer 4: External Services (DB, JWT)
```

**Dependency Rule:** Dependencies point inward only.

## Tech Stack

- Go 1.21+
- Gin (HTTP framework)
- GORM (ORM)
- PostgreSQL 15
- JWT v5 (Authentication)
- Viper (Configuration)
- Zap (Logging)

## Development

### Run locally

```bash
go run cmd/api/main.go
```

## Run with live reload (Air)

```bash
air
```

## Run tests

```bash
make test
```

## Run linter

```bash
make lint
```

## Run migrations

```bash
make migrate-up
```

## Environment Variables

See .env.example for required environment variables.

Copy and configure:

```bash
cp .env.example .env
```

## API Endpoints

### Public

```bash
- GET /health - Health check
- POST /api/v1/auth/login - User login
- POST /api/v1/auth/register - User registration
```

#### Protected (requires JWT)

```bash
GET /api/v1/users - List users
GET /api/v1/users/:id - Get user
PUT /api/v1/users/:id - Update user
DELETE /api/v1/users/:id - Delete user
```

## Testing

### Run all tests

```bash
make test
```

### Run with coverage

```bash
make test-coverage
```

### Run specific package

```bash
go test ./internal/usecase/auth/... -v
```
