# Task 4: gRPC Protobuf Setup and Compilation

This task guides you through defining the gRPC interfaces for token authentication and compilation using `protoc`.

## Prerequisites
- Completed Task 3.
- Protobuf compiler (`protoc`) installed on your OS and added to your system PATH.
- Go protobuf plugins installed. If not installed, run:
  ```bash
  go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
  go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
  ```
  Ensure your `$GOPATH/bin` or `%USERPROFILE%\go\bin` is in your environment PATH.

## Step-by-Step Instructions

### 1. Create directory for Protocol definitions
Create the proto directories at project root:
* **Command:**
  ```bash
  mkdir proto
  mkdir proto/auth
  ```

### 2. Define Auth gRPC Protobuf Contract
Create the protocol schema defining the Token validation contract:
* **File:** `proto/auth/auth.proto`
* **Content:**
  ```protobuf
  syntax = "proto3";
  package auth;
  
  option go_package = "github.com/eskapdk/spseicb-modern/proto/gen/auth";

  service AuthService {
    rpc ValidateToken(ValidateTokenRequest) returns (ValidateTokenResponse);
  }

  message ValidateTokenRequest {
    string token = 1;
  }

  message ValidateTokenResponse {
    bool valid = 1;
    string user_id = 2;
    string email = 3;
    repeated string roles = 4;
  }
  ```

> **Why `proto/gen/` and not the auth service?** The stubs are a contract that
> both the gateway and the auth service import. A package under a service's
> `internal/` tree cannot be imported from another module, so generating there
> makes the gateway impossible to compile. See
> [ADR 0001](../../adr/0001-generated-proto-code-lives-in-shared-module.md).

### 3. Create the shared contract module
The generated stubs need their own module so every service can depend on them:
* **File:** `proto/go.mod`
* **Content:**
  ```text
  module github.com/eskapdk/spseicb-modern/proto

  go 1.26
  ```
* Add it to the workspace in `go.work` alongside `./pkg` and the services.

### 4. Create Compilation Script
Create a helper compilation shell script to generate Go binding codes automatically:
* **File:** `scripts/proto-gen.sh`
* **Content:**
  ```bash
  #!/usr/bin/env bash
  set -euo pipefail

  OUT_DIR="proto/gen"
  mkdir -p "$OUT_DIR"

  protoc --proto_path=proto \
    --go_out="$OUT_DIR" --go_opt=paths=source_relative \
    --go-grpc_out="$OUT_DIR" --go-grpc_opt=paths=source_relative \
    proto/auth/auth.proto

  echo "Protobuf compiled successfully into ${OUT_DIR}/"
  ```

### 5. Execute Protobuf compiler script
Make script executable and run:
* **Commands:**
  ```bash
  chmod +x scripts/proto-gen.sh
  ./scripts/proto-gen.sh      # or: make proto-gen
  ```
* **Expected Output:**
  ```
  Protobuf compiled successfully into proto/gen/
  ```
  This creates two new files in `proto/gen/auth/`:
  - `auth.pb.go`
  - `auth_grpc.pb.go`

  Both declare `package auth` and are imported as
  `authpb "github.com/eskapdk/spseicb-modern/proto/gen/auth"`.

### 6. Commit Changes
Save your progress:
* **Commands:**
  ```bash
  git add proto/ scripts/proto-gen.sh go.work
  git commit -m "proto: define auth service contract and add compilation scripts"
  ```
