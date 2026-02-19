package handlers

import (
	"bytes"
	"encoding/json"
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
	err = db.AutoMigrate(
		&models.Admin{},
		&models.Category{},
		&models.Series{},
		&models.Tag{},
		&models.Post{},
		&models.PostVersion{},
		&models.Reference{},
	)
	require.NoError(t, err)
	return db
}

func jwtCfg() *config.JWTConfig {
	return &config.JWTConfig{Secret: "test-secret", ExpireHour: 24}
}

func TestAuthHandler_Login_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := setupTestDB(t)

	admin := &models.Admin{Username: "admin", DisplayName: "Admin"}
	require.NoError(t, admin.SetPassword("Admin@123"))
	db.Create(admin)

	authService := services.NewAuthService(db, jwtCfg())
	h := NewAuthHandler(authService)

	r := gin.New()
	r.POST("/login", h.Login)

	body, _ := json.Marshal(models.LoginRequest{Username: "admin", Password: "Admin@123"})
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/login", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var resp models.LoginResponse
	json.Unmarshal(w.Body.Bytes(), &resp)
	assert.NotEmpty(t, resp.Token)
	assert.Equal(t, "admin", resp.Admin.Username)
}

func TestAuthHandler_Login_InvalidBody(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := setupTestDB(t)

	authService := services.NewAuthService(db, jwtCfg())
	h := NewAuthHandler(authService)

	r := gin.New()
	r.POST("/login", h.Login)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/login", bytes.NewBufferString("invalid"))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestAuthHandler_Login_WrongCredentials(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := setupTestDB(t)

	admin := &models.Admin{Username: "admin", DisplayName: "Admin"}
	require.NoError(t, admin.SetPassword("Admin@123"))
	db.Create(admin)

	authService := services.NewAuthService(db, jwtCfg())
	h := NewAuthHandler(authService)

	r := gin.New()
	r.POST("/login", h.Login)

	body, _ := json.Marshal(models.LoginRequest{Username: "admin", Password: "wrong"})
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/login", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestAuthHandler_CreateAdmin_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := setupTestDB(t)

	authService := services.NewAuthService(db, jwtCfg())
	h := NewAuthHandler(authService)

	r := gin.New()
	r.POST("/admin/accounts", h.CreateAdmin)

	body, _ := json.Marshal(models.CreateAdminRequest{
		Username:    "newadmin",
		Password:    "Pass@123",
		DisplayName: "New Admin",
	})
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/admin/accounts", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)
}

func TestAuthHandler_CreateAdmin_InvalidBody(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := setupTestDB(t)

	authService := services.NewAuthService(db, jwtCfg())
	h := NewAuthHandler(authService)

	r := gin.New()
	r.POST("/admin/accounts", h.CreateAdmin)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/admin/accounts", bytes.NewBufferString("bad"))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestAuthHandler_CreateAdmin_Duplicate(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := setupTestDB(t)

	admin := &models.Admin{Username: "dup", DisplayName: "Dup"}
	require.NoError(t, admin.SetPassword("pass"))
	db.Create(admin)

	authService := services.NewAuthService(db, jwtCfg())
	h := NewAuthHandler(authService)

	r := gin.New()
	r.POST("/admin/accounts", h.CreateAdmin)

	body, _ := json.Marshal(models.CreateAdminRequest{
		Username:    "dup",
		Password:    "Pass@123",
		DisplayName: "Dup",
	})
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/admin/accounts", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestAuthHandler_ListAdmins(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := setupTestDB(t)

	for _, name := range []string{"admin1", "admin2"} {
		admin := &models.Admin{Username: name, DisplayName: name}
		_ = admin.SetPassword("pass")
		db.Create(admin)
	}

	authService := services.NewAuthService(db, jwtCfg())
	h := NewAuthHandler(authService)

	r := gin.New()
	r.GET("/admin/accounts", h.ListAdmins)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/admin/accounts", nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var result map[string][]models.Admin
	json.Unmarshal(w.Body.Bytes(), &result)
	assert.Len(t, result["admins"], 2)
}

func TestAuthHandler_GetProfile_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := setupTestDB(t)

	admin := &models.Admin{Username: "me", DisplayName: "Me"}
	_ = admin.SetPassword("pass")
	db.Create(admin)

	authService := services.NewAuthService(db, jwtCfg())
	h := NewAuthHandler(authService)

	r := gin.New()
	r.GET("/profile", func(c *gin.Context) {
		c.Set("admin_id", admin.ID)
		h.GetProfile(c)
	})

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/profile", nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}

func TestAuthHandler_GetProfile_Unauthorized(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := setupTestDB(t)

	authService := services.NewAuthService(db, jwtCfg())
	h := NewAuthHandler(authService)

	r := gin.New()
	r.GET("/profile", h.GetProfile)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/profile", nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestAuthHandler_GetProfile_NotFound(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := setupTestDB(t)

	authService := services.NewAuthService(db, jwtCfg())
	h := NewAuthHandler(authService)

	r := gin.New()
	r.GET("/profile", func(c *gin.Context) {
		c.Set("admin_id", uint64(999))
		h.GetProfile(c)
	})

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/profile", nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)
}
