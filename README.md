# SPSEICB Modern — Full-Stack Boilerplate

Production-ready boilerplate for the SPSE ICB re-engineering project.

## Tech Stack

- **Backend:** Go 1.26 microservices (Gin, gRPC, GORM, PostgreSQL)
- **Frontend:** React 19 + TypeScript + Vite + TanStack ecosystem
- **Infrastructure:** Docker Compose, multi-stage Docker builds

## Architecture

The gateway is the only public entry point. It verifies every request against
the auth service over gRPC, then proxies the authenticated call to the service
that owns the route.

```text
browser :5173  ──HTTP──▶  gateway :8080  ──gRPC :9081──▶  auth-service
                                         ──HTTP :8081──▶  auth-service
```

| Component | Port | Purpose |
|---|---|---|
| frontend | 5173 | React SPA (Vite dev server, proxies `/api` to the gateway) |
| gateway | 8080 | Public entry: auth check, CORS, security headers, routing |
| auth-service | 8081 | REST surface behind the gateway |
| auth-service | 9081 | gRPC `ValidateToken` used by the gateway |
| postgres | 5432 | One database per service |
| pgAdmin | 5050 | DB console (`admin@spseicb.local` / `admin`) |

## Quick Start

### Option A — locally, without Docker

Needs Go 1.26+, Node 20+, and (optionally) PostgreSQL. Use three terminals:

```bash
make run-auth       # auth-service: gRPC :9081 + HTTP :8081
make run-gateway    # gateway: :8080
make dev-frontend   # React dev server: :5173
```

Then verify the stack:

```bash
make smoke
```

### Option B — Docker

```bash
make up      # postgres, pgadmin, auth-service, gateway
make logs
make down
```

## Project Structure

```text
spseicb-modern/
├── pkg/            # Shared library: errors, response, logger, database
├── proto/          # .proto contracts + generated Go stubs (proto/gen/)
├── services/
│   ├── auth-service/   # Clean Architecture: domain, usecase, handler
│   └── gateway/        # API gateway: middleware, proxy, router
├── frontend/       # React 19 SPA
├── deployments/    # Dockerfiles + docker-compose.dev.yml
└── docs/           # Constitution, design spec, implementation plans
```

Generated proto code lives in `proto/gen/` — its own Go module — because a
service-local `internal/` package cannot be imported across module boundaries.
Never edit it by hand; run `make proto-gen` instead (requires `protoc`,
`protoc-gen-go`, and `protoc-gen-go-grpc`).

## Development

### Available Commands

Run `make help` for the full list.

| Command | Purpose |
|---|---|
| `make build` | Compile every Go module into `bin/` |
| `make test` | Go tests + frontend type-check and build |
| `make test-race` | Go tests with the race detector |
| `make lint` | `go vet` + `gofmt` check |
| `make tidy` | `go mod tidy` across every module |
| `make proto-gen` | Regenerate Go stubs from `proto/` |
| `make smoke` | Curl the gateway checklist against a running stack |

### Configuration

Copy `.env.example` for reference. Local development needs no `.env` — the
defaults in each service's `internal/config` already point at localhost.

### Screens

| Route | Access | Purpose |
|---|---|---|
| `/login` | public | Sign-in form (TanStack Form + Zod, rules from design §4.1) |
| `/` | protected | Dashboard: the identity the gateway resolved, plus gateway health |

The route guard redirects an unauthenticated visitor to `/login`, and the access
token is kept in memory only — never localStorage, never a readable cookie
(constitution §7.1) — so a page reload signs the user out until refresh-token
rotation exists.

Demo credentials are prefilled: `admin@spseicb.local` / `Admin#1234`.

### Auth flow

The token verifier is currently a stub: any non-empty token other than
`invalid-token` is accepted, and `POST /api/v1/auth/login` returns
`mock-token`. Replace `services/auth-service/internal/usecase/auth.go` with real
JWT verification once the user repository exists.

```bash
# rejected — no credential
curl -i http://localhost:8080/api/v1/auth/me

# accepted — gateway injects X-User-ID / X-User-Email / X-User-Roles
curl -i -H 'Authorization: Bearer mock-token' http://localhost:8080/api/v1/auth/me
```

## Continuous Integration

[`.github/workflows/ci.yml`](.github/workflows/ci.yml) runs on every push and PR
to `main`/`develop`:

| Job | Checks |
|---|---|
| `backend` | `make lint`, `make test-race`, `make build` |
| `proto-drift` | Regenerates stubs and fails if `proto/gen/` is stale |
| `frontend` | `npm ci` + `npm run build` (strict `tsc` then Vite) |
| `docs-portability` | Rejects machine-specific paths and `<your-org>` placeholders in `docs/` |

The last two exist because the implementation plans shipped code samples that
were never compiled, and paths that only worked on the author's machine.

## Documentation

- [Project Constitution](docs/constitution.md) — the governing rules
- [Architecture Decision Records](docs/adr/README.md) — why the structure is what it is
- [Technical Design](docs/superpowers/design/design.md) — architecture and data models
- [Implementation Plans](docs/superpowers/plans/2026-07-18-boilerplate-master.md) — task breakdown and as-built corrections

## License

MIT
