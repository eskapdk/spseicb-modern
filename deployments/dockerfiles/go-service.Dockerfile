# Shared multi-stage build for every Go service in the monorepo.
# Build from the repository root:
#   docker build -f deployments/dockerfiles/go-service.Dockerfile \
#     --build-arg SERVICE_PATH=services/auth-service .
FROM golang:1.26-alpine AS builder

WORKDIR /app

# Shared modules first: they change less often than service code, so the layer
# cache survives most rebuilds.
COPY pkg/ pkg/
COPY proto/ proto/

# The service keeps its original path so the `replace ../../pkg` directives in
# its go.mod still resolve. go.work is deliberately absent here — the workspace
# lists every module, but an image only ever contains one service.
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
