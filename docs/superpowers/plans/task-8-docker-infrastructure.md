# Task 8: Docker Infrastructure Setup

This task guides you through composing the Docker configurations that coordinate the microservices (Postgres, Auth Service, API Gateway).

## Prerequisites
- Completed Task 7.
- Installed Docker and Docker Compose on your OS.
- Current Directory: `D:\spseicb-modern`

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
* **File:** `D:\spseicb-modern\deployments\dockerfiles\go-service.Dockerfile`
* **Content:**
  ```dockerfile
  FROM golang:1.26-alpine AS builder
  WORKDIR /app
  COPY pkg/ pkg/
  COPY proto/ proto/
  COPY services/services.go services/
  # Copy specific service context
  ARG SERVICE_PATH
  COPY ${SERVICE_PATH} src/
  WORKDIR /app/src
  RUN CGO_ENABLED=0 GOOS=linux go build -o /app/bin/service cmd/main.go

  FROM alpine:latest
  RUN apk --no-cache add curl
  COPY --from=builder /app/bin/service /service
  EXPOSE 8080
  ENTRYPOINT ["/service"]
  ```

### 3. Write Compose Orchestration configuration
Assemble Postgres, PGAdmin, Auth Service, and API Gateway mapping environment coordinates:
* **File:** `D:\spseicb-modern\deployments\docker-compose.dev.yml`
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
