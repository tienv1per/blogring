package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/blogring/backend/internal/config"
	"github.com/blogring/backend/internal/models"
	"github.com/blogring/backend/internal/services"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func setupTestDB(t *testing.T) *gorm.DB {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	require.NoError(t, err)
	err = db.AutoMigrate(&models.Admin{})
	require.NoError(t, err)
	return db
}

func jwtConfig() *config.JWTConfig {
	return &config.JWTConfig{
		Secret:     "test-secret",
		ExpireHour: 24,
	}
}

func TestAuthMiddleware_NoHeader(t *testing.T) {
	gin.SetMode(gin.TestMode)

	db := setupTestDB(t)
	authService := services.NewAuthService(db, jwtConfig())

	r := gin.New()
	r.Use(AuthMiddleware(authService))
	r.GET("/test", func(c *gin.Context) {
		c.JSON(200, gin.H{"ok": true})
	})

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/test", nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
	assert.Contains(t, w.Body.String(), "missing authorization header")
}

func TestAuthMiddleware_InvalidFormat(t *testing.T) {
	gin.SetMode(gin.TestMode)

	db := setupTestDB(t)
	authService := services.NewAuthService(db, jwtConfig())

	r := gin.New()
	r.Use(AuthMiddleware(authService))
	r.GET("/test", func(c *gin.Context) {
		c.JSON(200, gin.H{"ok": true})
	})

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/test", nil)
	req.Header.Set("Authorization", "InvalidToken")
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
	assert.Contains(t, w.Body.String(), "invalid authorization format")
}

func TestAuthMiddleware_InvalidToken(t *testing.T) {
	gin.SetMode(gin.TestMode)

	db := setupTestDB(t)
	authService := services.NewAuthService(db, jwtConfig())

	r := gin.New()
	r.Use(AuthMiddleware(authService))
	r.GET("/test", func(c *gin.Context) {
		c.JSON(200, gin.H{"ok": true})
	})

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/test", nil)
	req.Header.Set("Authorization", "Bearer invalid.token.here")
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
	assert.Contains(t, w.Body.String(), "invalid or expired token")
}

func TestAuthMiddleware_ValidToken(t *testing.T) {
	gin.SetMode(gin.TestMode)

	db := setupTestDB(t)
	authService := services.NewAuthService(db, jwtConfig())

	admin := &models.Admin{Username: "admin", DisplayName: "Admin", Role: "admin"}
	admin.ID = 1
	token, err := authService.GenerateToken(admin)
	require.NoError(t, err)

	var capturedAdminID uint64
	var capturedUsername string

	r := gin.New()
	r.Use(AuthMiddleware(authService))
	r.GET("/test", func(c *gin.Context) {
		capturedAdminID = GetAdminID(c)
		val, _ := c.Get("username")
		capturedUsername, _ = val.(string)
		c.JSON(200, gin.H{"ok": true})
	})

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/test", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, uint64(1), capturedAdminID)
	assert.Equal(t, "admin", capturedUsername)
}

func TestGetAdminID_NotSet(t *testing.T) {
	gin.SetMode(gin.TestMode)

	r := gin.New()
	var result uint64
	r.GET("/test", func(c *gin.Context) {
		result = GetAdminID(c)
		c.JSON(200, gin.H{"ok": true})
	})

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/test", nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, uint64(0), result)
}

func TestGetAdminID_WrongType(t *testing.T) {
	gin.SetMode(gin.TestMode)

	r := gin.New()
	var result uint64
	r.GET("/test", func(c *gin.Context) {
		c.Set("admin_id", "not-a-uint64")
		result = GetAdminID(c)
		c.JSON(200, gin.H{"ok": true})
	})

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/test", nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, uint64(0), result)
}
