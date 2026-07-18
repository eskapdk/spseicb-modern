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
* **File:** `D:\spseicb-modern\proto\auth\auth.proto`
* **Content:**
  ```protobuf
  syntax = "proto3";
  package auth;
  
  option go_package = "github.com/<your-org>/spseicb-modern/services/auth-service/internal/handler/grpc/pb";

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

### 3. Create Compilation Script
Create a helper compilation shell script to generate Go binding codes automatically:
* **File:** `D:\spseicb-modern\scripts\proto-gen.sh`
* **Content:**
  ```bash
  #!/bin/bash
  mkdir -p services/auth-service/internal/handler/grpc/pb
  protoc --proto_path=proto \
    --go_out=services/auth-service/internal/handler/grpc/pb --go_opt=paths=source_relative \
    --go-grpc_out=services/auth-service/internal/handler/grpc/pb --go-grpc_opt=paths=source_relative \
    proto/auth/auth.proto
  echo "Protobuf compiled successfully!"
  ```

### 4. Execute Protobuf compiler script
Make script executable and run:
* **Commands (Git Bash / Linux):**
  ```bash
  chmod +x scripts/proto-gen.sh
  ./scripts/proto-gen.sh
  ```
* **Expected Output:**
  ```
  Protobuf compiled successfully!
  ```
  This creates two new files in `services/auth-service/internal/handler/grpc/pb/`:
  - `auth.pb.go`
  - `auth_grpc.pb.go`

### 5. Commit Changes
Save your progress:
* **Commands:**
  ```bash
  git add proto/auth/auth.proto scripts/proto-gen.sh services/auth-service/internal/handler/grpc/pb/
  git commit -m "proto: define auth service contract and add compilation scripts"
  ```
