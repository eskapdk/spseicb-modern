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
func NewPostgres(cfg Config) (*gorm.DB, error) {
	dsn := fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=disable",
		cfg.Host, cfg.Port, cfg.User, cfg.Password, cfg.DBName)
	return gorm.Open(postgres.Open(dsn), &gorm.Config{})
}
