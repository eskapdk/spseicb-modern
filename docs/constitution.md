# SPSE ICB Modern — Project Constitution

> **This document is the governing law of the SPSE ICB Modern codebase.**
> Every contributor must read, understand, and follow these principles.
> Violations must be caught in code review. No exception ships to production.

**Effective Date:** 2026-07-18
**Architecture Reference:** [Design Spec v2](file:///D:/spseicb-modern/docs/superpowers/specs/2026-07-16-spseicb-boilerplate-v2-design.md)

---

## Preamble

SPSE ICB Modern is a re-engineering of the legacy Java/Tapestry e-procurement system into a modern Go + React TanStack microservices architecture. This constitution ensures that every line of code, every service, and every decision aligns with the project's long-term goals: **maintainability, reusability, security, and correctness**.

The codebase serves Indonesia's government procurement system. Bugs here have regulatory and financial consequences. We build with discipline.

---

## 1. Architecture Principles

### 1.1 Microservices Boundaries

- **Each service owns its domain.** A service is the single source of truth for its bounded context.
- **Each service owns its database.** No service may directly query another service's database. Cross-service data access happens exclusively through gRPC or HTTP APIs.
- **Services communicate via gRPC for internal calls and REST for external/frontend calls.** gRPC is the primary inter-service protocol. REST endpoints are exposed for frontend consumption and external integrations.
- **The gateway is the only public entry point.** No backend service exposes ports to the public network except through the API gateway.

### 1.2 Shared Library (`pkg/`)

- **`pkg/` is infrastructure, not business logic.** It contains utilities (logger, response, pagination, crypto) that any service needs. It never contains domain-specific logic (no "lelang" or "rekanan" concepts in `pkg/`).
- **Every service must use `pkg/` for common concerns.** Do not reinvent the logger, response format, or error types. Import them.
- **`pkg/` changes require heightened review.** A change to `pkg/` affects every service. All `pkg/` PRs require at least two approvals.

### 1.3 Clean Architecture (Per Service)

Every service follows this layering. Dependencies point inward only.

```
domain/entity/       ← Pure structs, no framework imports
domain/repository/   ← Interfaces only, no implementations
usecase/             ← Business logic, depends on domain/ only
repository/          ← GORM implementations of domain/repository/ interfaces
handler/rest/        ← Gin HTTP handlers, depends on usecase/
handler/grpc/        ← gRPC server handlers, depends on usecase/
dto/                 ← Request/Response objects for handlers
config/              ← Service-specific configuration
```

**Rules:**
- `domain/` must never import `gorm`, `gin`, `grpc`, or any framework package.
- `usecase/` must never import `gin` or `gorm`. It receives interfaces.
- `handler/` must never contain business logic. It validates input, calls use case, formats output.
- `repository/` must never contain business logic. It translates between domain entities and database operations.

### 1.4 Proto Contracts

- All `.proto` files live in the top-level `proto/` directory.
- Proto files define the **contract** between services. Breaking changes to proto messages require a migration plan.
- Generated Go code from proto must never be manually edited.
- Backward compatibility: add new fields, never rename or remove existing ones without a deprecation period.

---

## 2. Go Coding Standards

### 2.1 Formatting & Style

- **All code must pass `gofmt` and `golangci-lint`.** CI rejects non-compliant code.
- **Follow [Effective Go](https://go.dev/doc/effective_go) and the [Go Code Review Comments](https://go.dev/wiki/CodeReviewComments).**
- Maximum function length: **50 lines** (excluding tests). If longer, refactor.
- Maximum file length: **400 lines**. If longer, split by responsibility.

### 2.2 Naming

| Element | Convention | Example |
|---|---|---|
| Package | lowercase, single word | `auth`, `pagination` |
| Exported func/type | PascalCase | `NewUserRepository`, `ValidateToken` |
| Unexported func/var | camelCase | `hashPassword`, `defaultTimeout` |
| Interface | `-er` suffix or descriptive noun | `UserRepository`, `TokenValidator` |
| Constants | PascalCase (not SCREAMING_CASE) | `MaxRetries`, `DefaultPageSize` |
| Test functions | `Test<Unit>_<Scenario>` | `TestLoginUseCase_InvalidPassword` |
| Files | snake_case | `user_repository.go`, `auth_handler.go` |

### 2.3 Error Handling

- **Never ignore errors.** Every `err` must be checked. Use `_ = fn()` only if the error is truly irrelevant AND you add a comment explaining why.
- **Wrap errors with context.** Use `fmt.Errorf("failed to find user %s: %w", id, err)`.
- **Use `pkg/errors` domain errors** for business-level errors. Handlers translate these to HTTP status codes.
- **Never panic in production code.** Panics are acceptable only in `init()` functions and test setup. The `pkg/middleware/recovery.go` catches panics as a safety net, not as a flow control mechanism.

```go
// WRONG
user, _ := repo.FindByID(ctx, id)

// WRONG
if err != nil {
    return err  // no context
}

// CORRECT
user, err := repo.FindByID(ctx, id)
if err != nil {
    return fmt.Errorf("login: find user by email %s: %w", email, err)
}
```

### 2.4 Dependency Injection

- **Manual DI only.** We do not use DI frameworks (wire, dig, fx). All wiring happens explicitly in `cmd/main.go`.
- Constructors follow the pattern `NewXxx(deps...) *Xxx`.
- All dependencies are passed as interfaces, not concrete types.

```go
// CORRECT
func NewLoginUseCase(repo domain.UserRepository, jwt auth.TokenService) *LoginUseCase {
    return &LoginUseCase{repo: repo, jwt: jwt}
}

// WRONG — concrete dependency
func NewLoginUseCase(repo *postgres.UserRepo) *LoginUseCase { ... }
```

### 2.5 Context

- **Always pass `context.Context` as the first parameter** to any function that does I/O (database, HTTP, gRPC).
- Never store `context.Context` in a struct.
- Use context for cancellation and request-scoped values (request ID, user claims). Never for optional parameters.

### 2.6 Concurrency

- Protect shared state with `sync.Mutex` or channels. Document which mutex protects which fields.
- Use `errgroup` for concurrent operations that can fail.
- All tests must pass with `-race` flag.

---

## 3. TypeScript & React Standards

### 3.1 File Naming & Structure

| Element | Convention | Example |
|---|---|---|
| Component files | kebab-case | `login-form.tsx`, `data-table.tsx` |
| Hook files | kebab-case with `use-` prefix | `use-auth.ts`, `use-pagination.ts` |
| Schema files | kebab-case with `.schema.ts` | `auth.schema.ts` |
| Type files | kebab-case | `api.ts`, `auth.ts` |
| Test files | `*.test.ts(x)` | `login-form.test.tsx` |

### 3.2 Component Rules

- **Named exports only.** No `export default`. This ensures consistent imports and better refactoring support.
- **Props interface naming:** `<ComponentName>Props`.
- **One component per file** for page-level and feature-level components. Small helper components may share a file.
- **No inline styles.** Use Tailwind classes or CSS modules.

```tsx
// CORRECT
export interface LoginFormProps {
  onSuccess?: () => void
}

export function LoginForm({ onSuccess }: LoginFormProps) { ... }

// WRONG
export default function LoginForm() { ... }
```

### 3.3 TypeScript Strictness

- **`strict: true` in tsconfig.** Non-negotiable.
- **No `any` type.** Use `unknown` and type-narrow. Exceptions require a `// eslint-disable-next-line` with justification comment.
- **Explicit return types** on all exported functions and hooks.
- **Use Zod for runtime validation.** Infer TypeScript types from Zod schemas (`z.infer<typeof schema>`) to avoid type duplication.

### 3.4 State Management Hierarchy

Use the **simplest tool** that fits:

1. **Component state** (`useState`) — UI-only state (open/closed, input values)
2. **URL state** (TanStack Router search params) — filters, pagination, sorting
3. **Server state** (TanStack Query) — API data with caching
4. **Global client state** (Zustand) — Only for cross-cutting UI state (sidebar collapsed, theme). Keep stores minimal.

**Forbidden:**
- No Redux. No MobX. No Context for frequently-updating state.
- No prop drilling beyond 2 levels. Use composition or Zustand.

### 3.5 TanStack Conventions

- **Router:** File-based routing under `src/routes/`. Route params validated with Zod via `validateSearch`.
- **Query:** All API calls go through TanStack Query hooks in `features/<name>/api/`. No raw `useEffect` + `fetch`.
- **Table:** All data tables use the shared `DataTable` component from `components/data/`. No one-off table implementations.
- **Form:** All forms use TanStack Form with `zodValidator()` adapter. No uncontrolled forms for data submission.

---

## 4. API Design Standards

### 4.1 URL Conventions

```
POST   /api/v1/auth/login           # Login
POST   /api/v1/auth/register        # Register
POST   /api/v1/auth/refresh         # Refresh token
GET    /api/v1/users                 # List users (paginated)
GET    /api/v1/users/:id             # Get single user
POST   /api/v1/users                 # Create user
PUT    /api/v1/users/:id             # Update user (full)
PATCH  /api/v1/users/:id             # Update user (partial)
DELETE /api/v1/users/:id             # Soft delete user
```

**Rules:**
- Plural nouns for resources (`/users`, not `/user`).
- No verbs in URLs (`/users`, not `/getUsers`). The HTTP method IS the verb.
- All endpoints versioned under `/api/v1/`.
- UUIDs for resource IDs, never auto-increment integers in URLs.

### 4.2 Response Format

Every response follows this structure. No exceptions.

```json
// Success
{
  "success": true,
  "data": { ... },
  "message": "User created successfully"
}

// Success with pagination
{
  "success": true,
  "data": [ ... ],
  "meta": {
    "page": 1,
    "limit": 10,
    "total": 150,
    "total_pages": 15
  }
}

// Error
{
  "success": false,
  "error": {
    "code": "VALIDATION_ERROR",
    "message": "Invalid email format",
    "details": [
      { "field": "email", "message": "must be a valid email address" }
    ]
  }
}
```

### 4.3 HTTP Status Codes

| Code | When |
|---|---|
| `200` | Successful GET, PUT, PATCH, DELETE |
| `201` | Successful POST (resource created) |
| `204` | Successful DELETE with no response body |
| `400` | Validation error, malformed request |
| `401` | Missing or invalid authentication token |
| `403` | Authenticated but insufficient permissions |
| `404` | Resource not found |
| `409` | Conflict (duplicate email, etc.) |
| `422` | Unprocessable entity (valid JSON but semantic error) |
| `429` | Rate limit exceeded |
| `500` | Internal server error (unexpected) |

### 4.4 Pagination

All list endpoints support:
```
GET /api/v1/users?page=1&limit=10&sort=created_at&order=desc&search=john
```

Default: `page=1, limit=10, sort=created_at, order=desc`. Maximum `limit=100`.

### 4.5 Request Headers

| Header | Purpose | Required |
|---|---|---|
| `Authorization: Bearer <token>` | JWT access token | Yes (protected routes) |
| `X-Request-ID` | Request tracing | Auto-injected by gateway |
| `Accept-Language: id\|en` | i18n preference | Optional (default: `id`) |
| `Content-Type: application/json` | Request body format | Yes (POST/PUT/PATCH) |

---

## 5. Database Standards

### 5.1 Schema Ownership

- Each service owns its tables exclusively.
- No cross-database joins. If service A needs data from service B, it calls B's gRPC API.
- Each service manages its own migrations in `services/<name>/migrations/`.

### 5.2 Table Naming

| Element | Convention | Example |
|---|---|---|
| Tables | snake_case, plural | `users`, `role_permissions` |
| Columns | snake_case | `created_at`, `password_hash` |
| Primary keys | `id` (UUID) | `id UUID PRIMARY KEY` |
| Foreign keys | `<table_singular>_id` | `user_id`, `role_id` |
| Indexes | `idx_<table>_<columns>` | `idx_users_email` |
| Join tables | `<table1>_<table2>` alphabetical | `role_permissions`, `user_roles` |

### 5.3 Column Standards

- **Primary keys:** Always UUID (`uuid_generate_v4()`). Never auto-increment.
- **Timestamps:** Always include `created_at` and `updated_at` with `DEFAULT CURRENT_TIMESTAMP`.
- **Soft deletes:** Use `deleted_at TIMESTAMP` (GORM convention). Add index on `deleted_at`.
- **Booleans:** Use `is_` prefix: `is_active`, `is_verified`.
- **Strings:** Always specify `VARCHAR(n)` with explicit length. Never unbounded `TEXT` for fields with known limits.

### 5.4 Migration Rules

- Migrations are **forward-only** in production. Never edit an applied migration.
- Every `.up.sql` must have a corresponding `.down.sql` that fully reverses it.
- Number migrations sequentially: `000001_`, `000002_`, etc.
- Migration names describe the change: `000004_add_phone_to_users.up.sql`.
- **Destructive migrations** (drop column, drop table) require explicit approval and a data backup plan.
- Seed data (roles, permissions) goes in separate migration files, not mixed with schema DDL.

### 5.5 Query Standards

- All queries use parameterized inputs. No string concatenation for SQL values.
- Use GORM scopes for reusable query logic (pagination, soft delete, sorting).
- Complex queries that GORM can't express cleanly may use raw SQL via `db.Raw()`, but must be reviewed carefully.
- Avoid `SELECT *`. Specify columns explicitly when performance matters.

---

## 6. Testing Policy

### 6.1 Coverage Targets

| Layer | Target | Enforcement |
|---|---|---|
| `usecase/` (business logic) | **80%** minimum | CI blocks merge below threshold |
| `repository/` (data access) | **70%** minimum | CI warns below threshold |
| `handler/` (HTTP/gRPC) | **60%** minimum | CI warns below threshold |
| `pkg/` (shared library) | **80%** minimum | CI blocks merge below threshold |
| Frontend utilities/hooks | **80%** minimum | CI warns below threshold |
| Frontend components | **60%** minimum | CI warns below threshold |

### 6.2 Test Types Required

| Type | Where | Tools |
|---|---|---|
| **Unit tests** | Every `usecase/` and `pkg/` | Go: `testify` mocks. TS: `vitest` |
| **Integration tests** | Every `repository/` | Real PostgreSQL (testcontainers or test DB) |
| **Handler tests** | Every REST endpoint | `httptest` with mocked use cases |
| **Component tests** | Shared components, form components | React Testing Library |

### 6.3 Test Naming

```go
// Go: TestUnit_Scenario_ExpectedResult
func TestLoginUseCase_ValidCredentials_ReturnsToken(t *testing.T) { ... }
func TestLoginUseCase_InvalidPassword_ReturnsUnauthorized(t *testing.T) { ... }
func TestUserRepository_FindByEmail_UserNotFound(t *testing.T) { ... }
```

```typescript
// TypeScript: describe(Unit) → it(should behavior)
describe('LoginForm', () => {
  it('should show validation error for empty email', () => { ... })
  it('should call login mutation on valid submit', () => { ... })
})
```

### 6.4 Test Rules

- **Tests must be deterministic.** No reliance on time, random values, or external services without mocking.
- **Tests must be independent.** Each test sets up and tears down its own state.
- **All tests must pass with `go test -race ./...`** to detect data races.
- **No test skips in CI** without a tracking issue.

---

## 7. Security Policy

### 7.1 Authentication

- **JWT access tokens:** 15-minute expiry, stored in memory only (never localStorage, never cookies).
- **JWT refresh tokens:** 7-day expiry, stored as `httpOnly` + `Secure` + `SameSite=Strict` cookie. Hashed in database.
- **Password hashing:** bcrypt with cost 12. Never MD5, SHA1, or plain SHA256 for passwords.
- **Token refresh:** Silent refresh before access token expires. On refresh failure → force re-login.

### 7.2 Authorization

- **RBAC is mandatory** for all non-public endpoints.
- Gateway validates the JWT via gRPC to auth-service on every request.
- Gateway injects `X-User-ID`, `X-User-Email`, `X-User-Roles` headers after validation.
- Services must verify `X-User-Roles` against their endpoint requirements. Never trust the client.

### 7.3 Input Validation

- **Validate at the handler layer** before passing to use case. Use `pkg/validator` + Gin binding.
- **Validate at the frontend** using Zod schemas. But never trust frontend validation — always re-validate server-side.
- **Sanitize all user input** that will be rendered in HTML to prevent XSS.
- **Maximum request body size:** 10MB default, configurable per endpoint for file uploads.

### 7.4 Secrets Management

- **No secrets in code.** Ever. Not even "temporary" ones.
- All secrets via environment variables, loaded by Viper.
- `.env` files are in `.gitignore`. Only `.env.example` with placeholder values is committed.
- JWT secrets must be at least 32 characters, randomly generated.
- Database passwords must differ between environments.

### 7.5 CORS

- Development: allow `localhost:5173` only.
- Production: explicit whitelist of allowed origins. Never `*` in production.

### 7.6 Security Headers

All responses from the gateway include:
```
X-Content-Type-Options: nosniff
X-Frame-Options: DENY
X-XSS-Protection: 1; mode=block
Strict-Transport-Security: max-age=31536000; includeSubDomains (production only)
Content-Security-Policy: default-src 'self'
```

---

## 8. Git Workflow

### 8.1 Branch Strategy

```
main          ← Production-ready code. Protected. Deploy from here.
  └── develop ← Integration branch. PRs merge here first.
       ├── feature/auth-login    ← New features
       ├── feature/data-table    ← New features
       ├── fix/token-expiry      ← Bug fixes
       ├── refactor/user-repo    ← Refactoring
       └── docs/api-guide        ← Documentation
```

**Rules:**
- `main` is always deployable. Never push directly.
- `develop` receives PRs. Merge to `main` via release PR after QA.
- Feature branches are short-lived (< 1 week). Long-lived branches become stale.
- Delete branch after merge.

### 8.2 Commit Convention

```
type(scope): subject

body (optional)

footer (optional)
```

| Type | When |
|---|---|
| `feat` | New feature |
| `fix` | Bug fix |
| `refactor` | Code restructuring without behavior change |
| `test` | Adding or fixing tests |
| `docs` | Documentation only |
| `chore` | Build, CI, dependency updates |
| `style` | Formatting, no logic change |
| `perf` | Performance improvement |

**Scope** = affected component: `auth`, `gateway`, `pkg/logger`, `frontend`, `ci`.

```
feat(auth-service): implement JWT refresh token rotation
fix(pkg/pagination): fix off-by-one in total_pages calculation
test(gateway): add integration tests for auth middleware
docs(constitution): add testing policy section
chore(deps): update GORM to v1.25.12
```

**Rules:**
- Subject: imperative mood, lowercase, no period. Max 72 characters.
- Body: wrap at 80 characters. Explain *why*, not *what* (the code shows *what*).
- Reference issue numbers: `Closes #42`, `Fixes #17`.

### 8.3 Pull Request Rules

- **Title** follows commit convention format.
- **Description** must include: what changed, why, how to test.
- **All CI checks must pass** before review.
- **Minimum 1 approval** for service code, **2 approvals** for `pkg/` or `proto/`.
- **No self-merges.** Author cannot approve their own PR.
- **Squash merge** to keep history clean.
- **Maximum PR size:** 400 lines changed (excluding generated files). Larger PRs must be split.

---

## 9. Code Review Standards

### 9.1 Reviewer Checklist

Every reviewer must verify:

- [ ] **Correctness:** Does the code do what it claims?
- [ ] **Architecture:** Does it follow Clean Architecture layers? No layer violations?
- [ ] **Error handling:** Are all errors checked, wrapped, and translated correctly?
- [ ] **Security:** No hardcoded secrets? Input validated? Auth checked?
- [ ] **Tests:** Are there tests? Do they cover edge cases? Are they meaningful (not just line coverage)?
- [ ] **API contract:** Does the response match the standard format?
- [ ] **Naming:** Consistent with conventions in this constitution?
- [ ] **Performance:** No obvious N+1 queries? Appropriate use of pagination?
- [ ] **Documentation:** Exported functions have comments? Complex logic explained?

### 9.2 Review Etiquette

- Be constructive. Explain *why* a change is needed, not just *what*.
- Use suggestions, not commands.
- Distinguish between **blocking** (must fix) and **nit** (nice to have).
- Respond to reviews within 24 hours.
- If you disagree with feedback, discuss — don't ignore.

---

## 10. Dependency Management

### 10.1 Adding Dependencies

Before adding any new dependency, ask:

1. **Do we really need it?** Can we solve this with Go stdlib or existing `pkg/` code?
2. **Is it maintained?** Last commit < 6 months? Active issue triage?
3. **Is it trustworthy?** Known maintainers? Reasonable number of dependents?
4. **License compatible?** MIT, Apache 2.0, BSD are acceptable. GPL is not.

New dependencies require a comment in the PR explaining the justification.

### 10.2 Update Policy

- **Security patches:** Apply within 48 hours.
- **Minor updates:** Monthly review, batch update.
- **Major updates:** Individual PR with migration notes and testing.
- Use `go mod tidy` and `npm audit` regularly.

### 10.3 Forbidden Dependencies

| Dependency | Reason | Alternative |
|---|---|---|
| `gorm.io/gorm` outside `pkg/database` or `repository/` | GORM must not leak into domain or usecase | Pass interfaces |
| `gin` outside `handler/` | Framework must not leak into business logic | Use stdlib types |
| `reflect` in production code | Performance and complexity | Use generics or interfaces |
| Any DI framework (wire, dig, fx) | Manual DI is explicit and debuggable | Constructor injection |
| `github.com/sirupsen/logrus` | We standardized on Zap | `pkg/logger` |

---

## 11. Documentation Standards

### 11.1 What Must Be Documented

| Artifact | Documentation Required |
|---|---|
| Every `pkg/` package | Package comment + exported function comments |
| Every gRPC service | Proto comments on services and messages |
| Every REST endpoint | Handler comment with route, method, auth requirements |
| Every migration | Comment in SQL explaining the change |
| Architecture decisions | ADR in `docs/` if it changes this constitution |
| New service | Entry in README + route config in gateway |

### 11.2 Go Documentation

```go
// Package auth provides JWT token management and RBAC middleware
// for the SPSE ICB microservices architecture.
package auth

// CreateToken generates a signed JWT access token for the given user.
// The token includes user ID, email, and roles as claims.
// Expiry is controlled by the tokenExpiry configuration.
func CreateToken(claims UserClaims, secret string, expiry time.Duration) (string, error) {
```

### 11.3 API Documentation

Each service maintains an `api.md` in `docs/api/<service-name>.md` documenting:
- All endpoints with method, path, auth requirements
- Request/response examples
- Error codes specific to that service

---

## 12. Shared Library (`pkg/`) Governance

### 12.1 What Belongs in `pkg/`

✅ **Yes:**
- Infrastructure code used by 2+ services (logger, config, response, errors, middleware)
- Protocol-level utilities (pagination, validator, crypto)
- Interface definitions for cross-cutting concerns (storage, email, PDF)

❌ **No:**
- Domain-specific business logic (lelang rules, rekanan validation)
- Service-specific handlers or use cases
- One-off utilities used by only one service

### 12.2 Backward Compatibility

- `pkg/` follows semantic versioning principles even within the monorepo.
- **Non-breaking changes** (add new functions, add optional parameters): merge normally.
- **Breaking changes** (rename, remove, change signatures): require deprecation notice in the PR, and all consuming services must be updated in the same PR or within the same sprint.

### 12.3 Adding a New Package to `pkg/`

1. Open a discussion issue explaining: what it does, which services will use it, why it can't live in a single service.
2. Get at least one peer approval on the design before implementation.
3. Implement with tests (80% coverage minimum).
4. Document the package and usage examples.

---

## 13. Service Creation Guidelines

### 13.1 When to Create a New Service

Create a new service when:
- It owns a **distinct bounded context** (e.g., "auctions" vs "vendor management").
- It has a **separate data ownership** (its own tables that no other service needs to join).
- It can be **developed and deployed independently**.
- It maps to a **distinct team or squad** responsibility.

### 13.2 When NOT to Create a New Service

Do not create a new service when:
- The functionality is a **small feature** within an existing service's domain.
- It would require **synchronous calls on every request** to another service (sign of wrong boundary).
- You're just trying to keep files small — refactor within the service instead.

### 13.3 New Service Checklist

- [ ] Generated from `services/_template/` via `create-service.sh`
- [ ] Has its own `go.mod` importing `pkg/`
- [ ] Has its own database (added to `init-databases.sql`)
- [ ] Has at least a `/health` endpoint
- [ ] Has at least one gRPC service definition in `proto/`
- [ ] Added to `docker-compose.dev.yml`
- [ ] Added to gateway `routes.yaml`
- [ ] Has README documenting purpose and endpoints
- [ ] Initial migration files created
- [ ] CI pipeline includes the new service

---

## Amendments

This constitution is a living document. To change it:

1. Open a PR with the proposed change to `constitution.md`.
2. Include the **rationale** for the change in the PR description.
3. Require **2 approvals** from senior contributors.
4. Update the effective date at the top.
5. Announce the change to the team.

Changing the constitution is serious. The bar for approval is higher than code changes. Rules exist because we learned from past mistakes — removing them requires demonstrating that the original concern no longer applies.

---

**End of Constitution**
