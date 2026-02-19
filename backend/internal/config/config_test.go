package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLoadFromDefaults(t *testing.T) {
	cfg := LoadFromDefaults()

	assert.Equal(t, "8080", cfg.Server.Port)
	assert.Equal(t, "debug", cfg.Server.Mode)
	assert.Contains(t, cfg.Database.DSN, "blogring")
	assert.Equal(t, "localhost:6379", cfg.Redis.Addr)
	assert.Len(t, cfg.ElasticSearch.Addresses, 1)
	assert.Equal(t, "http://localhost:9200", cfg.ElasticSearch.Addresses[0])
	assert.Equal(t, "localhost:9000", cfg.MinIO.Endpoint)
	assert.Equal(t, "minioadmin", cfg.MinIO.AccessKey)
	assert.Equal(t, "minioadmin", cfg.MinIO.SecretKey)
	assert.Equal(t, "blogring", cfg.MinIO.Bucket)
	assert.False(t, cfg.MinIO.UseSSL)
	assert.Equal(t, 24, cfg.JWT.ExpireHour)
	assert.NotEmpty(t, cfg.JWT.Secret)
}

func TestLoad_Success(t *testing.T) {
	tmpDir := t.TempDir()
	cfgFile := filepath.Join(tmpDir, "config.yaml")

	content := `
server:
  port: "9090"
  mode: "release"
database:
  dsn: "testdsn"
redis:
  addr: "redis:6379"
  password: "pass"
  db: 1
elasticsearch:
  addresses:
    - "http://es:9200"
minio:
  endpoint: "minio:9000"
  access_key: "key"
  secret_key: "secret"
  bucket: "test"
  use_ssl: true
jwt:
  secret: "testsecret"
  expire_hour: 48
`
	err := os.WriteFile(cfgFile, []byte(content), 0644)
	require.NoError(t, err)

	cfg, err := Load(cfgFile)
	require.NoError(t, err)

	assert.Equal(t, "9090", cfg.Server.Port)
	assert.Equal(t, "release", cfg.Server.Mode)
	assert.Equal(t, "testdsn", cfg.Database.DSN)
	assert.Equal(t, "redis:6379", cfg.Redis.Addr)
	assert.Equal(t, "pass", cfg.Redis.Password)
	assert.Equal(t, 1, cfg.Redis.DB)
	assert.Equal(t, "http://es:9200", cfg.ElasticSearch.Addresses[0])
	assert.Equal(t, "minio:9000", cfg.MinIO.Endpoint)
	assert.Equal(t, "key", cfg.MinIO.AccessKey)
	assert.Equal(t, "secret", cfg.MinIO.SecretKey)
	assert.Equal(t, "test", cfg.MinIO.Bucket)
	assert.True(t, cfg.MinIO.UseSSL)
	assert.Equal(t, "testsecret", cfg.JWT.Secret)
	assert.Equal(t, 48, cfg.JWT.ExpireHour)
}

func TestLoad_FileNotFound(t *testing.T) {
	_, err := Load("/nonexistent/config.yaml")
	assert.Error(t, err)
}

func TestLoad_InvalidYAML(t *testing.T) {
	tmpDir := t.TempDir()
	cfgFile := filepath.Join(tmpDir, "config.yaml")

	err := os.WriteFile(cfgFile, []byte("invalid: [yaml: content"), 0644)
	require.NoError(t, err)

	_, err = Load(cfgFile)
	assert.Error(t, err)
}
