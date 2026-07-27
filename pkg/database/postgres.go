// Package database provides the shared PostgreSQL connection helper. Services
// own their own schema (constitution §5.1); this package only builds the pool.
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
