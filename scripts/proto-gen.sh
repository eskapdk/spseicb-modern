#!/bin/bash
mkdir -p services/auth-service/internal/handler/grpc/pb
protoc --proto_path=proto \
  --go_out=services/auth-service/internal/handler/grpc/pb --go_opt=paths=source_relative \
  --go-grpc_out=services/auth-service/internal/handler/grpc/pb --go-grpc_opt=paths=source_relative \
  proto/auth/auth.proto
echo "Protobuf compiled successfully!"