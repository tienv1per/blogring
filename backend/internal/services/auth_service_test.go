package services

import (
	"testing"
	"time"

	"github.com/blogring/backend/internal/config"
	"github.com/blogring/backend/internal/models"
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

func jwtConfig() *config.JWTConfig {
	return &config.JWTConfig{
		Secret:     "test-secret-key",
		ExpireHour: 24,
	}
}

func TestAuthService_Login_Success(t *testing.T) {
	db := setupTestDB(t)
	svc := NewAuthService(db, jwtConfig())

	// Create admin
	admin := &models.Admin{Username: "testadmin", DisplayName: "Test Admin", Role: "admin"}
	require.NoError(t, admin.SetPassword("password123"))
	require.NoError(t, db.Create(admin).Error)

	resp, err := svc.Login("testadmin", "password123")
	require.NoError(t, err)
	assert.NotEmpty(t, resp.Token)
	assert.Equal(t, "testadmin", resp.Admin.Username)
}

func TestAuthService_Login_WrongPassword(t *testing.T) {
	db := setupTestDB(t)
	svc := NewAuthService(db, jwtConfig())

	admin := &models.Admin{Username: "testadmin", DisplayName: "Test Admin"}
	require.NoError(t, admin.SetPassword("password123"))
	require.NoError(t, db.Create(admin).Error)

	_, err := svc.Login("testadmin", "wrongpassword")
	assert.Error(t, err)
	assert.Equal(t, "invalid credentials", err.Error())
}

func TestAuthService_Login_UserNotFound(t *testing.T) {
	db := setupTestDB(t)
	svc := NewAuthService(db, jwtConfig())

	_, err := svc.Login("nonexistent", "password123")
	assert.Error(t, err)
	assert.Equal(t, "invalid credentials", err.Error())
}

func TestAuthService_GenerateToken(t *testing.T) {
	db := setupTestDB(t)
	svc := NewAuthService(db, jwtConfig())

	admin := &models.Admin{Username: "testadmin", DisplayName: "Test", Role: "admin"}
	admin.ID = 1

	token, err := svc.GenerateToken(admin)
	require.NoError(t, err)
	assert.NotEmpty(t, token)
}

func TestAuthService_ValidateToken_Success(t *testing.T) {
	db := setupTestDB(t)
	svc := NewAuthService(db, jwtConfig())

	admin := &models.Admin{Username: "testadmin", DisplayName: "Test", Role: "admin"}
	admin.ID = 42

	token, err := svc.GenerateToken(admin)
	require.NoError(t, err)

	claims, err := svc.ValidateToken(token)
	require.NoError(t, err)
	assert.Equal(t, uint64(42), claims.AdminID)
	assert.Equal(t, "testadmin", claims.Username)
	assert.Equal(t, "admin", claims.Role)
}

func TestAuthService_ValidateToken_Invalid(t *testing.T) {
	db := setupTestDB(t)
	svc := NewAuthService(db, jwtConfig())

	_, err := svc.ValidateToken("invalid.token.string")
	assert.Error(t, err)
}

func TestAuthService_ValidateToken_WrongSecret(t *testing.T) {
	db := setupTestDB(t)
	svc1 := NewAuthService(db, &config.JWTConfig{Secret: "secret1", ExpireHour: 24})
	svc2 := NewAuthService(db, &config.JWTConfig{Secret: "secret2", ExpireHour: 24})

	admin := &models.Admin{Username: "testadmin", DisplayName: "Test", Role: "admin"}
	admin.ID = 1

	token, err := svc1.GenerateToken(admin)
	require.NoError(t, err)

	_, err = svc2.ValidateToken(token)
	assert.Error(t, err)
}

func TestAuthService_ValidateToken_Expired(t *testing.T) {
	db := setupTestDB(t)
	svc := NewAuthService(db, &config.JWTConfig{Secret: "test", ExpireHour: 0})

	admin := &models.Admin{Username: "testadmin", DisplayName: "Test", Role: "admin"}
	admin.ID = 1

	// Generate with 0h expiry — token is immediately expired
	token, err := svc.GenerateToken(admin)
	require.NoError(t, err)

	// Wait a moment so it truly expires
	time.Sleep(2 * time.Second)

	_, err = svc.ValidateToken(token)
	assert.Error(t, err)
}

func TestAuthService_CreateAdmin_Success(t *testing.T) {
	db := setupTestDB(t)
	svc := NewAuthService(db, jwtConfig())

	req := &models.CreateAdminRequest{
		Username:    "newadmin",
		Password:    "Pass@123",
		DisplayName: "New Admin",
		Bio:         "Test bio",
	}

	admin, err := svc.CreateAdmin(req)
	require.NoError(t, err)
	assert.Equal(t, "newadmin", admin.Username)
	assert.Equal(t, "New Admin", admin.DisplayName)
	assert.NotNil(t, admin.Bio)
	assert.Equal(t, "Test bio", *admin.Bio)
}

func TestAuthService_CreateAdmin_Duplicate(t *testing.T) {
	db := setupTestDB(t)
	svc := NewAuthService(db, jwtConfig())

	req := &models.CreateAdminRequest{
		Username:    "dup",
		Password:    "Pass@123",
		DisplayName: "Dup",
	}

	_, err := svc.CreateAdmin(req)
	require.NoError(t, err)

	_, err = svc.CreateAdmin(req)
	assert.Error(t, err)
	assert.Equal(t, "username already exists", err.Error())
}

func TestAuthService_CreateAdmin_NoBio(t *testing.T) {
	db := setupTestDB(t)
	svc := NewAuthService(db, jwtConfig())

	req := &models.CreateAdminRequest{
		Username:    "nobioadmin",
		Password:    "Pass@123",
		DisplayName: "No Bio Admin",
	}

	admin, err := svc.CreateAdmin(req)
	require.NoError(t, err)
	assert.Nil(t, admin.Bio)
}

func TestAuthService_ListAdmins(t *testing.T) {
	db := setupTestDB(t)
	svc := NewAuthService(db, jwtConfig())

	// Create two admins
	for _, name := range []string{"admin1", "admin2"} {
		admin := &models.Admin{Username: name, DisplayName: name}
		_ = admin.SetPassword("pass")
		db.Create(admin)
	}

	admins, err := svc.ListAdmins()
	require.NoError(t, err)
	assert.Len(t, admins, 2)
}

func TestAuthService_GetAdminByID_Success(t *testing.T) {
	db := setupTestDB(t)
	svc := NewAuthService(db, jwtConfig())

	admin := &models.Admin{Username: "findme", DisplayName: "Find Me"}
	_ = admin.SetPassword("pass")
	db.Create(admin)

	found, err := svc.GetAdminByID(admin.ID)
	require.NoError(t, err)
	assert.Equal(t, "findme", found.Username)
}

func TestAuthService_GetAdminByID_NotFound(t *testing.T) {
	db := setupTestDB(t)
	svc := NewAuthService(db, jwtConfig())

	_, err := svc.GetAdminByID(999)
	assert.Error(t, err)
}
