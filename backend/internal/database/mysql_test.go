package database

import (
	"testing"

	"github.com/blogring/backend/internal/config"
	"github.com/stretchr/testify/assert"
)

func TestNewMySQL_InvalidDSN(t *testing.T) {
	cfg := &config.DatabaseConfig{
		DSN: "invalid:invalid@tcp(localhost:9999)/nonexistent?timeout=1s",
	}
	_, err := NewMySQL(cfg)
	assert.Error(t, err)
}
