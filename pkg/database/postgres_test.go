package database_test

import (
	"testing"

	"github.com/eskapdk/spseicb-modern/pkg/database"
	"github.com/stretchr/testify/assert"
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
