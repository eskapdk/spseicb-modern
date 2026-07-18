# Task 0: Workspace Cleanup and Module Initialization

This task guides you through cleaning up the existing legacy structures in the workspace and setting up a clean Go multi-module workspace (`go.work`) with placeholders.

## Prerequisites
- Installed Go 1.26+
- Powershell or Command Prompt (within the project root `D:\spseicb-modern`)

## Step-by-Step Instructions

### 1. Wipe existing code structure
Delete all existing code folders to ensure we start from absolute zero:
* **Command (PowerShell):**
  ```powershell
  Remove-Item -Recurse -Force backend, frontend, pkg
  ```
* **Expected Output:** The directories `backend`, `frontend`, and `pkg` are completely removed.

### 2. Initialize fresh folder structure
Create the required directory boundaries:
* **Command:**
  ```bash
  mkdir pkg
  mkdir services
  mkdir services/gateway
  mkdir services/auth-service
  mkdir frontend
  ```

### 3. Create Shared Package Module (`pkg/go.mod`)
Create the file `pkg/go.mod` to define the shared module path:
* **File:** `D:\spseicb-modern\pkg\go.mod`
* **Content:**
  ```go
  module github.com/<your-org>/spseicb-modern/pkg

  go 1.26
  ```

### 4. Create Gateway Service Module (`services/gateway/go.mod`)
Create the file `services/gateway/go.mod`:
* **File:** `D:\spseicb-modern\services/gateway/go.mod`
* **Content:**
  ```go
  module github.com/<your-org>/spseicb-modern/services/gateway

  go 1.26
  ```

### 5. Create Auth Service Module (`services/auth-service/go.mod`)
Create the file `services/auth-service/go.mod`:
* **File:** `D:\spseicb-modern\services/auth-service/go.mod`
* **Content:**
  ```go
  module github.com/<your-org>/spseicb-modern/services/auth-service

  go 1.26
  ```

### 6. Create Service Dummy File
Create a dummy file at the services directory to support future wildcard compilation scopes:
* **File:** `D:\spseicb-modern\services/services.go`
* **Content:**
  ```go
  package services
  ```

### 7. Create Root Go Workspace (`go.work`)
Create a `go.work` file at the root of `D:\spseicb-modern\` to link all Go modules together:
* **File:** `D:\spseicb-modern\go.work`
* **Content:**
  ```go
  go 1.26

  use (
  	./pkg
  	./services/auth-service
  	./services/gateway
  )
  ```

### 8. Verify Workspace Configuration
Run the Go workspace command to verify that all modules are loaded:
* **Command:**
  ```bash
  go work use
  ```
* **Expected Output:** Command runs without outputting errors, verifying workspace bindings are correct.

### 9. Commit Changes
Save your progress:
* **Commands:**
  ```bash
  git add go.work pkg/go.mod services/gateway/go.mod services/auth-service/go.mod services/services.go
  git commit -m "chore: clean workspace and initialize go workspace modules"
  ```
