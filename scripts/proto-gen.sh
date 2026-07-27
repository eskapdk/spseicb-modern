#!/usr/bin/env bash
# Compiles proto contracts into the shared `proto` Go module.
# Output lands in proto/gen/<package>/ so that every service module can import
# it. Generated code must never be edited by hand — rerun this script instead.
set -euo pipefail

OUT_DIR="proto/gen"
mkdir -p "$OUT_DIR"

protoc --proto_path=proto \
  --go_out="$OUT_DIR" --go_opt=paths=source_relative \
  --go-grpc_out="$OUT_DIR" --go-grpc_opt=paths=source_relative \
  proto/auth/auth.proto

echo "Protobuf compiled successfully into ${OUT_DIR}/"
