# SPSEICB Full-Stack Boilerplate Design Specification

**Date:** 2026-07-09  
**Project:** SPSEICB Modern - Full-Stack Boilerplate  
**Architecture:** Clean Architecture with Monorepo Structure  

---

## 1. Project Overview

### 1.1 Purpose

Create a production-ready, full-stack boilerplate for re-engineering SPSEICB from Java/JSP to Golang + React with Tanstack.

### 1.2 Scope

**In Scope:**
- Clean Architecture structure (backend)
- JWT authentication & RBAC structure
- Docker development environment
- CI/CD pipeline skeleton
- Database migrations
- Testing infrastructure
- Code quality standards

**Out of Scope:**
- Business logic (tender, evaluation, etc.)
- Domain models implementation
- Email, PDF, file upload
- Digital signature
- Multi-language support

### 1.3 Project Structure

```
spseicb-modern/
├── backend/          # Golang API
├── frontend/         # React SPA
├── docs/            # Documentation
├── .github/         # CI/CD
└── docker-compose.yml
```

---

## 2. Technology Stack

### 2.1 Backend
- **Language:** Go 1.21+
- **Framework:** Gin 1.9+
- **ORM:** GORM 2.0+
- **Database:** PostgreSQL 15
- **Auth:** JWT (golang-jwt/jwt v5)
- **Config:** Viper
- **Logging:** Zap
- **Testing:** Testify

### 2.2 Frontend
- **Runtime:** React 18
- **Language:** TypeScript 5
- **Build:** Vite 5
- **Routing:** @tanstack/react-router
- **State:** @tanstack/react-query + Zustand
- **Styling:** TailwindCSS 3
- **Components:** shadcn/ui
- **Validation:** Zod
- **HTTP:** Axios

### 2.3 Infrastructure
- **Container:** Docker + Docker Compose
- **CI/CD:** GitHub Actions
- **DB Admin:** pgAdmin 4

---

## 3. Backend Architecture

### 3.1 Clean Architecture Layers

```
┌─────────────────────────────────────────┐
│  4. Frameworks & Drivers (HTTP, DB)     │
├─────────────────────────────────────────┤
│  3. Interface Adapters (Handlers, Repos)│
├─────────────────────────────────────────┤
│  2. Use Cases (Business Logic)          │
├─────────────────────────────────────────┤
│  1. Domain (Entities, Interfaces)       │
└─────────────────────────────────────────┘
```

**Dependency Rule:** Dependencies point inward only.

### 3.2 Directory Structure

```
backend/
├── cmd/api/main.go              # Entry point
├── internal/
│   ├── domain/                  # Layer 1: Entities & interfaces
│   ├── usecase/                 # Layer 2: Business logic
│   ├── repository/postgres/     # Layer 3: Data access
│   ├── handler/rest/            # Layer 3: HTTP handlers
│   └── infrastructure/          # Layer 4: External services
├── pkg/                         # Public utilities
├── config/                      # Configuration
├── migrations/                  # SQL migrations
└── scripts/                     # Helper scripts
```

### 3.3 Authentication Flow

1. User sends credentials to `POST /api/auth/login`
2. Handler validates request
3. UseCase verifies credentials via Repository
4. Generate JWT token
5. Return token to client
6. Client sends token in `Authorization: Bearer <token>` header
7. Middleware validates token and injects user context

### 3.4 API Response Format

**Success:**
```json
{
  "success": true,
  "data": {},
  "message": "Operation successful"
}
```

**Error:**
```json
{
  "success": false,
  "error": {
    "code": "NOT_FOUND",
    "message": "Resource not found"
  }
}
```

---

## 4. Frontend Architecture

### 4.1 Directory Structure

```
frontend/
├── src/
│   ├── routes/                  # Tanstack Router (file-based)
│   │   ├── __root.tsx
│   │   ├── index.tsx
│   │   ├── login.tsx
│   │   └── _authenticated/      # Protected routes
│   ├── features/                # Feature modules (empty)
│   ├── components/              # Shared components
│   │   ├── ui/                  # shadcn/ui components
│   │   └── layout/              # Layout components
│   ├── lib/
│   │   ├── api/                 # API client + Tanstack Query
│   │   ├── auth/                # Auth context & hooks
│   │   ├── utils/               # Utilities
│   │   └── schemas/             # Zod schemas
│   ├── types/                   # TypeScript types
│   └── hooks/                   # Custom hooks
├── public/
└── tests/
```

### 4.2 State Management Strategy

1. **Server State:** Tanstack Query (API data, caching)
2. **Auth State:** React Context (user info, tokens)
3. **UI State:** Zustand (modals, sidebar, minimal local state)
4. **Form State:** Tanstack Form + Zod validation

### 4.3 Authentication Flow

1. User submits login form
2. Zod validates input
3. Tanstack Query mutation calls API
4. Store token in memory + httpOnly cookie
5. Update auth context
6. Navigate to dashboard

### 4.4 Protected Routes

Routes in `_authenticated/` folder require authentication. Automatic redirect to login if not authenticated.

---

## 5. Infrastructure & DevOps

### 5.1 Docker Compose Services

```yaml
services:
  postgres:      # PostgreSQL 15
  pgadmin:       # Database GUI
  backend:       # Golang API (port 8080)
  frontend:      # React app (port 5173)
```

### 5.2 Development Commands

```bash
# Start all services
make up

# View logs
make logs

# Run migrations
make migrate-up

# Run tests
make test

# Stop all services
make down
```

### 5.3 Environment Variables

**Backend (.env):**
```
ENV=development
PORT=8080
DB_HOST=localhost
DB_PORT=5432
DB_NAME=spseicb_dev
DB_USER=spseicb
DB_PASSWORD=spseicb123
JWT_SECRET=your-secret-key
JWT_EXPIRY=24h
LOG_LEVEL=debug
```

**Frontend (.env):**
```
VITE_API_URL=http://localhost:8080
VITE_APP_NAME=SPSEICB Modern
```

### 5.4 CI/CD Pipeline

**GitHub Actions:**
- Run on push/PR to main
- Lint code (golangci-lint, ESLint)
- Run tests (go test, vitest)
- Build Docker images
- Run security scans

---

## 6. Code Quality & Standards

### 6.1 Backend (Golang)

**Standards:**
- Follow Effective Go
- Use `gofmt` for formatting
- CamelCase for exports, camelCase for private
- Comment all exported functions
- Error wrapping with context
- Table-driven tests

**Linting:**
- golangci-lint with strict config
- Minimum 80% coverage for critical paths

### 6.2 Frontend (TypeScript)

**Standards:**
- ESLint + Prettier
- PascalCase for components
- kebab-case for files
- Named exports (no default)
- Props interface: `ComponentNameProps`
- Custom hooks: `use` prefix

**TypeScript:**
- Strict mode enabled
- No `any` types
- Explicit return types for exported functions

### 6.3 Git Workflow

**Branches:**
- `main` - production
- `develop` - integration
- `feature/name` - features
- `fix/name` - bug fixes

**Commit Convention:**
```
type(scope): message

Types: feat, fix, docs, style, refactor, test, chore
Example: feat(auth): implement JWT refresh token
```

---

## 7. Security

### 7.1 Backend
- JWT tokens with short expiry (24h access, 7d refresh)
- Refresh tokens in httpOnly cookies
- bcrypt password hashing (cost 12)
- CORS whitelist
- SQL injection prevention (parameterized queries)
- Rate limiting ready
- Security headers (X-Frame-Options, X-XSS-Protection)

### 7.2 Frontend
- Access tokens in memory only
- Refresh tokens in httpOnly cookies
- No tokens in localStorage
- React XSS protection (built-in)
- CSRF token ready
- Content Security Policy ready

---

## 8. Testing Strategy

### 8.1 Backend Testing

**Unit Tests:**
- Use cases: Mock repositories
- Repositories: Test DB (testcontainers)
- Coverage target: 80%

**Integration Tests:**
- Full HTTP flow
- Real database
- Test transactions

**Example:**
```go
func TestLoginUseCase_Execute(t *testing.T) {
    mockRepo := new(MockUserRepository)
    usecase := NewLoginUseCase(mockRepo)
    
    mockRepo.On("FindByEmail", mock.Anything, "test@example.com").
        Return(&User{ID: "123"}, nil)
    
    token, err := usecase.Execute(ctx, "test@example.com", "password")
    
    assert.NoError(t, err)
    assert.NotEmpty(t, token)
}
```

### 8.2 Frontend Testing

**Unit Tests:**
- Utility functions
- Custom hooks
- Vitest + React Testing Library

**Component Tests:**
```typescript
import { render, screen } from '@testing-library/react'
import { Button } from './Button'

test('renders button with text', () => {
  render(<Button>Click me</Button>)
  expect(screen.getByText('Click me')).toBeInTheDocument()
})
```

---

## 9. Database

### 9.1 Migration Files

```
migrations/
├── 000001_create_users_table.up.sql
├── 000001_create_users_table.down.sql
├── 000002_create_roles_table.up.sql
├── 000002_create_roles_table.down.sql
├── 000003_create_permissions_table.up.sql
└── 000003_create_permissions_table.down.sql
```

### 9.2 RBAC Schema (Ready)

```sql
CREATE TABLE users (
    id UUID PRIMARY KEY,
    email VARCHAR(255) UNIQUE NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    full_name VARCHAR(255) NOT NULL,
    is_active BOOLEAN DEFAULT true,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP
);

CREATE TABLE roles (
    id UUID PRIMARY KEY,
    name VARCHAR(50) UNIQUE NOT NULL
);

CREATE TABLE permissions (
    id UUID PRIMARY KEY,
    name VARCHAR(100) UNIQUE NOT NULL,
    resource VARCHAR(50) NOT NULL,
    action VARCHAR(50) NOT NULL
);

CREATE TABLE user_roles (
    user_id UUID REFERENCES users(id),
    role_id UUID REFERENCES roles(id),
    PRIMARY KEY (user_id, role_id)
);

CREATE TABLE role_permissions (
    role_id UUID REFERENCES roles(id),
    permission_id UUID REFERENCES permissions(id),
    PRIMARY KEY (role_id, permission_id)
);
```

---

## 10. Development Workflow

### 10.1 Getting Started

```bash
# 1. Clone repository
git clone https://github.com/your-org/spseicb-modern.git
cd spseicb-modern

# 2. Copy environment files
cp backend/.env.example backend/.env
cp frontend/.env.example frontend/.env

# 3. Start Docker containers
make up

# 4. Run migrations
make migrate-up

# 5. Access applications
# Frontend: http://localhost:5173
# Backend: http://localhost:8080
# Backend Health: http://localhost:8080/health
# pgAdmin: http://localhost:5050
```

### 10.2 Adding New Features

**Backend:**
1. Create entity in `internal/domain/entity/`
2. Define repository interface in `internal/domain/repository/`
3. Implement repository in `internal/repository/postgres/`
4. Create use case in `internal/usecase/`
5. Create handler in `internal/handler/rest/`
6. Register routes in `router.go`
7. Write tests

**Frontend:**
1. Create feature folder in `src/features/`
2. Create components
3. Create API hooks with Tanstack Query
4. Create routes in `src/routes/`
5. Add TypeScript types
6. Write tests

### 10.3 Database Changes

```bash
# Create migration
cd backend
migrate create -ext sql -dir migrations -seq add_new_table

# Edit up and down files
# migrations/000004_add_new_table.up.sql
# migrations/000004_add_new_table.down.sql

# Apply migration
make migrate-up

# Rollback if needed
make migrate-down
```

---

## 11. Production Deployment Checklist

### 11.1 Pre-Deployment
- [ ] All tests passing
- [ ] Code review completed
- [ ] Security audit done
- [ ] Performance testing done
- [ ] Documentation updated

### 11.2 Configuration
- [ ] Change JWT_SECRET to strong random value
- [ ] Update CORS origins to production domains
- [ ] Configure SSL/TLS certificates
- [ ] Set LOG_LEVEL to "info" or "warn"
- [ ] Configure database connection limits
- [ ] Set up monitoring and alerting

### 11.3 Security
- [ ] Enable HTTPS only
- [ ] Configure security headers
- [ ] Set up rate limiting
- [ ] Enable CSRF protection
- [ ] Review and lock down CORS
- [ ] Audit dependencies

---

## 12. Success Criteria

This boilerplate is successful when:

1. **Development Ready:**
   - Setup completes in < 15 minutes
   - All dependencies install without errors
   - Docker containers start successfully
   - Migrations run cleanly

2. **Testing Ready:**
   - Test infrastructure works
   - CI/CD runs tests automatically
   - Code coverage tools integrated

3. **Production Ready:**
   - Can deploy to production
   - Monitoring functional
   - Security best practices implemented
   - Performance optimized

4. **Documentation Complete:**
   - Setup guide clear
   - API documentation available
   - Architecture documented
   - Contributing guidelines clear

5. **Extensible:**
   - Easy to add features
   - Clear patterns established
   - New developers understand quickly

---

## 13. Appendix

### 13.1 Key Dependencies

**Backend (go.mod):**
```go
require (
    github.com/gin-gonic/gin v1.9.1
    github.com/golang-jwt/jwt/v5 v5.2.0
    github.com/spf13/viper v1.18.2
    go.uber.org/zap v1.26.0
    gorm.io/gorm v1.25.5
    gorm.io/driver/postgres v1.5.4
    github.com/go-playground/validator/v10 v10.16.0
    github.com/stretchr/testify v1.8.4
    golang.org/x/crypto v0.17.0
)
```

**Frontend (package.json):**
```json
{
  "dependencies": {
    "react": "^18.2.0",
    "@tanstack/react-router": "^1.0.0",
    "@tanstack/react-query": "^5.0.0",
    "axios": "^1.6.0",
    "zod": "^3.22.0",
    "zustand": "^4.4.0"
  },
  "devDependencies": {
    "typescript": "^5.3.0",
    "vite": "^5.0.0",
    "vitest": "^1.0.0",
    "eslint": "^8.56.0",
    "prettier": "^3.1.0"
  }
}
```

### 13.2 Useful Commands

```bash
# Docker
docker-compose up -d
docker-compose down
docker-compose logs -f

# Backend
cd backend
go run cmd/api/main.go
go test -v ./...
go test -cover ./...
golangci-lint run

# Frontend
cd frontend
npm run dev
npm run build
npm test
npm run lint
npm run type-check

# Database
psql -h localhost -U spseicb -d spseicb_dev
pg_dump spseicb_dev > backup.sql
```

---

## Conclusion

This boilerplate provides a solid foundation for re-engineering SPSEICB from Java/JSP to Golang + React. It implements Clean Architecture, includes comprehensive tooling, and follows industry best practices.

The boilerplate is intentionally minimal in business logic, focusing on infrastructure, patterns, and tooling for rapid feature development.

**Next Steps:**
1. Review and approve this design specification ✓
2. Create implementation plan (writing-plans skill)
3. Begin implementation
4. Iterate based on feedback

---

**End of Design Specification**
