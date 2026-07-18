# SPSE ICB Modern — Fullstack Boilerplate Foundation Plan Master Index

This is the main checklist and navigation hub for setting up the microservices boilerplate from absolute scratch (fresh from zero). You (the developer) will be executing these tasks manually.

## 9 Tasks Breakdown

Follow each task sequentially. Each task file contains full instructions, code snippets, execution commands, and expected outputs.

| Task | File Path | Focus |
|---|---|---|
| **Task 0** | [task-0-cleanup-and-init.md](file:///D:/spseicb-modern/docs/superpowers/plans/task-0-cleanup-and-init.md) | Clean stub files, initialize `go.work` and module definitions |
| **Task 1** | [task-1-shared-errors-responses.md](file:///D:/spseicb-modern/docs/superpowers/plans/task-1-shared-errors-responses.md) | Shared packages `pkg/errors` and `pkg/response` (HTTP codes wrapper) |
| **Task 2** | [task-2-shared-logger.md](file:///D:/spseicb-modern/docs/superpowers/plans/task-2-shared-logger.md) | Shared package `pkg/logger` (Zap structured logging + request ID) |
| **Task 3** | [task-3-shared-database.md](file:///D:/spseicb-modern/docs/superpowers/plans/task-3-shared-database.md) | Shared package `pkg/database` (PostgreSQL client pool setup using GORM) |
| **Task 4** | [task-4-grpc-proto-setup.md](file:///D:/spseicb-modern/docs/superpowers/plans/task-4-grpc-proto-setup.md) | gRPC schema definition `proto/auth/auth.proto` and `protoc` generation script |
| **Task 5** | [task-5-auth-service-grpc.md](file:///D:/spseicb-modern/docs/superpowers/plans/task-5-auth-service-grpc.md) | Auth Service backend domain entity, usecase validation, and gRPC server |
| **Task 6** | [task-6-go-api-gateway.md](file:///D:/spseicb-modern/docs/superpowers/plans/task-6-go-api-gateway.md) | Go API Gateway with Gin routing, reverse proxy, and gRPC auth interceptor |
| **Task 7** | [task-7-frontend-setup.md](file:///D:/spseicb-modern/docs/superpowers/plans/task-7-frontend-setup.md) | Vite, TypeScript, React 19 package config setup and build sanity checks |
| **Task 8** | [task-8-docker-infrastructure.md](file:///D:/spseicb-modern/docs/superpowers/plans/task-8-docker-infrastructure.md) | Docker Compose multi-service setup and multi-stage Docker build files |

---

## Success Validation Checklist
After completing all tasks, verify the full stack operates correctly:

1. **Containers Up:**
   ```bash
   docker-compose -f deployments/docker-compose.dev.yml up -d
   ```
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
