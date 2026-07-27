# Task 3: Shared Package `pkg/database` (GORM Postgres setup)

This task guides you through implementing the GORM connection wrapper for PostgreSQL.

## Prerequisites
- Completed Task 2.
- Current Directory: `pkg`

## Step-by-Step Instructions

### 1. Write the Unit Test
Create a database connection test checking connection errors for invalid database coordinates:
* **File:** `pkg/database/postgres_test.go`
* **Content:**
  ```go
  package database_test

  import (
  	"testing"
  	"github.com/stretchr/testify/assert"
  	"github.com/eskapdk/spseicb-modern/pkg/database"
  )

  func TestPostgres_InvalidConn(t *testing.T) {
  	config := database.Config{
  		Host:     "invalid_host_name_db",
  		Port:     5432,
  		DBName:   "test_db",
  		User:     "postgres",
  		Password: "password",
  	}
  	db, err := database.NewPostgres(config)
  	assert.Error(t, err)
  	assert.Nil(t, db)
  }
  ```

### 2. Verify Test Fails
Confirm compiler check failure:
* **Command:**
  ```bash
  go test -v ./database/...
  ```
* **Expected Output:** Compiler error indicating package `database` is undefined.

### 3. Add Dependencies
Add GORM and GORM PostgreSQL driver dependencies:
* **Commands:**
  ```bash
  go get gorm.io/gorm@v1.25.12
  go get gorm.io/driver/postgres@v1.5.11
  ```

### 4. Implement database postgres client helper
Create connection initialization code mapping structure config parameters:
* **File:** `pkg/database/postgres.go`
* **Content:**
  ```go
  package database

  import (
  	"fmt"
  	"gorm.io/driver/postgres"
  	"gorm.io/gorm"
  )

  // Config wraps coordinates required to establish db pool bindings.
  type Config struct {
  	Host     string
  	Port     int
  	DBName   string
  	User     string
  	Password string
  }

  // NewPostgres creates an active gorm database connection pointer.
  // On failure it returns a nil handle: gorm.Open otherwise hands back a *gorm.DB
  // that carries the error internally, which callers routinely mistake for a
  // usable connection.
  func NewPostgres(cfg Config) (*gorm.DB, error) {
  	dsn := fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=disable",
  		cfg.Host, cfg.Port, cfg.User, cfg.Password, cfg.DBName)

  	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
  	if err != nil {
  		return nil, fmt.Errorf("connect postgres %s:%d/%s: %w", cfg.Host, cfg.Port, cfg.DBName, err)
  	}
  	return db, nil
  }
  ```

  > **Note:** returning `gorm.Open(...)` directly — as an earlier draft of this
  > plan did — makes `TestPostgres_InvalidConn` fail. `gorm.Open` returns a
  > non-nil `*gorm.DB` even when the connection fails, while the test asserts a
  > nil handle. Wrapping the error also satisfies constitution §2.3.

### 5. Verify Tests Pass
Run the tests:
* **Command:**
  ```bash
  go test -v ./database/...
  ```
* **Expected Output:**
  ```
  === RUN   TestPostgres_InvalidConn
  --- PASS: TestPostgres_InvalidConn (0.01s)
  PASS
  ok      github.com/eskapdk/spseicb-modern/pkg/database  0.021s
  ```

### 6. Commit Changes
Save your progress:
* **Commands:**
  ```bash
  git add pkg/database/postgres.go pkg/database/postgres_test.go pkg/go.mod pkg/go.sum
  git commit -m "feat(pkg): implement GORM postgres connector"
  ```
