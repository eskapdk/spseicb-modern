# Task 8: Docker Infrastructure Setup

This task guides you through composing the Docker configurations that coordinate the microservices (Postgres, Auth Service, API Gateway).

## Prerequisites
- Completed Task 7.
- Installed Docker and Docker Compose on your OS.
- Current Directory: `the repository root`

## Step-by-Step Instructions

### 1. Create build directories
Create infrastructure directories:
* **Command:**
  ```bash
  mkdir deployments
  mkdir deployments/dockerfiles
  ```

### 2. Write Multi-Stage Go compilation Dockerfile
Create the Go services standard builder layer:
* **File:** `deployments/dockerfiles/go-service.Dockerfile`
* **Content:**
  ```dockerfile
  FROM golang:1.26-alpine AS builder
  WORKDIR /app
  COPY pkg/ pkg/
  COPY proto/ proto/

  # Keep the service at its original path so the `replace ../../pkg` directives
  # in its go.mod still resolve. Copying it to /app/src instead would make them
  # point outside the build context and the build fails.
  ARG SERVICE_PATH
  COPY ${SERVICE_PATH}/ ${SERVICE_PATH}/
  WORKDIR /app/${SERVICE_PATH}

  RUN go mod download
  RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -o /app/bin/service ./cmd

  FROM alpine:3.20
  RUN apk --no-cache add curl ca-certificates \
      && adduser -D -u 10001 appuser
  COPY --from=builder /app/bin/service /service
  USER appuser
  EXPOSE 8080
  ENTRYPOINT ["/service"]
  ```

  > `go.work` is deliberately **not** copied: it lists every module, but an image
  > only ever contains one service. The `replace` directives cover the build.

### 3. Write Compose Orchestration configuration
Assemble Postgres, PGAdmin, Auth Service, and API Gateway mapping environment coordinates:
* **File:** `deployments/docker-compose.dev.yml`
* **Content:**
  ```yaml
  services:
    postgres:
      image: postgres:16-alpine
      environment:
        POSTGRES_USER: postgres
        POSTGRES_PASSWORD: postgres
      ports:
        - "5432:5432"
      volumes:
        - pg_data:/var/lib/postgresql/data
      healthcheck:
        test: ["CMD-SHELL", "pg_isready -U postgres"]
        interval: 5s
        timeout: 5s
        retries: 5

    auth-service:
      build:
        context: ../
        dockerfile: deployments/dockerfiles/go-service.Dockerfile
        args:
          SERVICE_PATH: services/auth-service
      ports:
        - "9081:9081"
      depends_on:
        postgres:
          condition: service_healthy

    gateway:
      build:
        context: ../
        dockerfile: deployments/dockerfiles/go-service.Dockerfile
        args:
          SERVICE_PATH: services/gateway
      ports:
        - "8080:8080"
      depends_on:
        - auth-service

  volumes:
    pg_data:
  ```

### 4. Build Docker container images
Compile the Docker layout structures:
* **Command:**
  ```bash
  docker-compose -f deployments/docker-compose.dev.yml build
  ```
* **Expected Output:** All intermediate builder steps run successfully, showing:
  ```
  Successfully built <gateway-image-hash>
  Successfully built <auth-service-image-hash>
  ```

### 5. Commit Changes
Save your progress:
* **Commands:**
  ```bash
  git add deployments/
  git commit -m "infra: setup dev orchestration and base dockerfiles"
  ```
