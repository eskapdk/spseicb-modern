GO_PKGS := ./pkg/... ./proto/... ./services/auth-service/... ./services/gateway/...
COMPOSE := docker compose -f deployments/docker-compose.dev.yml

.DEFAULT_GOAL := help

.PHONY: help
help:
	@echo "Local development (no Docker required):"
	@echo "  make run-auth      - Run auth-service   (gRPC :9081, HTTP :8081)"
	@echo "  make run-gateway   - Run API gateway    (HTTP :8080)"
	@echo "  make dev-frontend  - Run React dev server (:5173)"
	@echo "  make smoke         - Curl the gateway checklist against a running stack"
	@echo ""
	@echo "Build & quality:"
	@echo "  make build         - Compile every Go module into bin/"
	@echo "  make test          - Run Go + frontend tests"
	@echo "  make test-race     - Run Go tests with the race detector"
	@echo "  make lint          - go vet + gofmt check"
	@echo "  make fmt           - Format all Go code"
	@echo "  make tidy          - go mod tidy across every module"
	@echo "  make proto-gen     - Regenerate Go stubs from proto/"
	@echo ""
	@echo "Docker:"
	@echo "  make up            - Start postgres, pgadmin, auth-service, gateway"
	@echo "  make down          - Stop all containers"
	@echo "  make logs          - Follow container logs"
	@echo "  make clean         - Stop containers, drop volumes, remove build output"

# ---------------------------------------------------------------- local run --

.PHONY: run-auth
run-auth:
	cd services/auth-service && go run ./cmd

.PHONY: run-gateway
run-gateway:
	cd services/gateway && go run ./cmd

.PHONY: dev-frontend
dev-frontend:
	cd frontend && npm run dev

# Exercises the success checklist from the master plan against a running stack.
.PHONY: smoke
smoke:
	@echo "1. gateway health (expect 200)"
	@curl -s -o /dev/null -w '   -> %{http_code}\n' http://localhost:8080/health
	@echo "2. protected route without token (expect 401)"
	@curl -s -o /dev/null -w '   -> %{http_code}\n' http://localhost:8080/api/v1/auth/some-action
	@echo "3. protected route with token (expect 404 from downstream)"
	@curl -s -o /dev/null -w '   -> %{http_code}\n' \
		-H 'Authorization: Bearer mock-token' http://localhost:8080/api/v1/auth/some-action
	@echo "4. login passthrough (expect 200)"
	@curl -s -o /dev/null -w '   -> %{http_code}\n' -X POST http://localhost:8080/api/v1/auth/login \
		-H 'Content-Type: application/json' -d '{"email":"admin@spseicb.local","password":"password123"}'

# ------------------------------------------------------------ build & tests --

.PHONY: build
build:
	cd services/auth-service && go build -o ../../bin/auth-service ./cmd
	cd services/gateway && go build -o ../../bin/gateway ./cmd
	@echo "Binaries written to bin/"

.PHONY: test
test:
	go test $(GO_PKGS)
	cd frontend && npm run build

.PHONY: test-race
test-race:
	go test -race $(GO_PKGS)

.PHONY: lint
lint:
	go vet $(GO_PKGS)
	@test -z "$$(gofmt -l pkg proto services)" || \
		(echo "gofmt needed in:" && gofmt -l pkg proto services && exit 1)

.PHONY: fmt
fmt:
	gofmt -w pkg proto services

.PHONY: tidy
tidy:
	go mod tidy -C pkg
	go mod tidy -C proto
	go mod tidy -C services/auth-service
	go mod tidy -C services/gateway

.PHONY: proto-gen
proto-gen:
	./scripts/proto-gen.sh

# ------------------------------------------------------------------- docker --

.PHONY: up
up:
	$(COMPOSE) up -d --build
	@echo "Gateway:  http://localhost:8080/health"
	@echo "pgAdmin:  http://localhost:5050 (admin@spseicb.local / admin)"

.PHONY: down
down:
	$(COMPOSE) down

.PHONY: logs
logs:
	$(COMPOSE) logs -f

.PHONY: clean
clean:
	-$(COMPOSE) down -v
	rm -rf bin frontend/dist
