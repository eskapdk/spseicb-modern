# SPSE ICB Modern — Fullstack Boilerplate Foundation Plan Master Index

This is the main checklist and navigation hub for setting up the microservices boilerplate from absolute scratch (fresh from zero). You (the developer) will be executing these tasks manually.

## 9 Tasks Breakdown

Follow each task sequentially. Each task file contains full instructions, code snippets, execution commands, and expected outputs.

| Task | File Path | Focus |
|---|---|---|
| **Task 0** | [task-0-cleanup-and-init.md](task-0-cleanup-and-init.md) | Clean stub files, initialize `go.work` and module definitions |
| **Task 1** | [task-1-shared-errors-responses.md](task-1-shared-errors-responses.md) | Shared packages `pkg/errors` and `pkg/response` (HTTP codes wrapper) |
| **Task 2** | [task-2-shared-logger.md](task-2-shared-logger.md) | Shared package `pkg/logger` (Zap structured logging + request ID) |
| **Task 3** | [task-3-shared-database.md](task-3-shared-database.md) | Shared package `pkg/database` (PostgreSQL client pool setup using GORM) |
| **Task 4** | [task-4-grpc-proto-setup.md](task-4-grpc-proto-setup.md) | gRPC schema definition `proto/auth/auth.proto` and `protoc` generation script |
| **Task 5** | [task-5-auth-service-grpc.md](task-5-auth-service-grpc.md) | Auth Service backend domain entity, usecase validation, and gRPC server |
| **Task 6** | [task-6-go-api-gateway.md](task-6-go-api-gateway.md) | Go API Gateway with Gin routing, reverse proxy, and gRPC auth interceptor |
| **Task 7** | [task-7-frontend-setup.md](task-7-frontend-setup.md) | Vite, TypeScript, React 19 package config setup and build sanity checks |
| **Task 8** | [task-8-docker-infrastructure.md](task-8-docker-infrastructure.md) | Docker Compose multi-service setup and multi-stage Docker build files |

---

## Status — all 9 tasks complete

Verified end to end on 2026-07-27. Where a task's code sample contradicted
either its own tests or another task, the working implementation in the repo is
the source of truth; the samples here have been corrected to match. The one
change that sets a rule for future services is recorded in
[ADR 0001](../../adr/0001-generated-proto-code-lives-in-shared-module.md):
generated proto stubs live in the shared `proto/gen/` module, never inside a
service's `internal/` tree.

Corrections applied to these plans:

| Task | Was | Now |
|---|---|---|
| 3 | `return gorm.Open(...)` — contradicted its own test | returns a nil handle plus a wrapped error |
| 4 | stubs generated into `auth-service/internal/.../pb` | generated into the shared `proto/gen/` module |
| 5, 6 | imported the service-internal `pb` package | import `authpb ".../proto/gen/auth"` |
| 6 | `/health` proxied downstream (502 when auth-service is down) | gateway answers its own probe |
| 8 | service copied to `/app/src`, breaking `replace ../../pkg` | service keeps its path inside the image |

## Success Validation Checklist
After completing all tasks, verify the full stack operates correctly.

Run `make smoke` for all four checks at once, or step through them manually:

1. **Containers Up:**
   ```bash
   docker compose -f deployments/docker-compose.dev.yml up -d
   ```
   Without Docker, run the stack natively in three terminals instead:
   `make run-auth`, `make run-gateway`, `make dev-frontend`.
2. **Ping Health:**
   ```bash
   curl -s http://localhost:8080/health
   ```
3. **Verify Auth Validation (Fail):**
   ```bash
   curl -i http://localhost:8080/api/v1/auth/some-action
   # Expected: HTTP 401 Unauthorized (Missing Bearer Token)
   ```
4. **Verify Auth Validation (Pass):**
   ```bash
   curl -i -H "Authorization: Bearer mock-token" http://localhost:8080/api/v1/auth/some-action
   # Expected: HTTP 404 Route Not Found (meaning token verified, passed Gateway to Downstream, and hit downstream fallback)
   ```
