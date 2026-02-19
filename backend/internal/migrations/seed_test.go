package migrations

import (
	"testing"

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
		&models.Tag{},
	)
	require.NoError(t, err)
	return db
}

func TestSeedAdmins(t *testing.T) {
	db := setupTestDB(t)

	err := SeedAdmins(db, DefaultSeeds)
	require.NoError(t, err)

	var admins []models.Admin
	db.Find(&admins)
	assert.Len(t, admins, 3)

	// Check specific accounts using fresh variables
	var admin1 models.Admin
	db.Where("username = ?", "admin").First(&admin1)
	assert.Equal(t, "Admin", admin1.DisplayName)
	assert.Equal(t, "superadmin", admin1.Role)
	assert.True(t, admin1.CheckPassword("Admin@123"))

	var admin2 models.Admin
	db.Where("username = ?", "tien").First(&admin2)
	assert.Equal(t, "Tien Nguyen", admin2.DisplayName)
	assert.True(t, admin2.CheckPassword("Tien@123"))

	var admin3 models.Admin
	db.Where("username = ?", "editor").First(&admin3)
	assert.Equal(t, "Editor", admin3.DisplayName)
	assert.True(t, admin3.CheckPassword("Editor@123"))
}

func TestSeedAdmins_Idempotent(t *testing.T) {
	db := setupTestDB(t)

	// Run twice
	err := SeedAdmins(db, DefaultSeeds)
	require.NoError(t, err)

	err = SeedAdmins(db, DefaultSeeds)
	require.NoError(t, err)

	var count int64
	db.Model(&models.Admin{}).Count(&count)
	assert.Equal(t, int64(3), count)
}

func TestSeedCategories(t *testing.T) {
	db := setupTestDB(t)

	err := SeedCategories(db)
	require.NoError(t, err)

	var categories []models.Category
	db.Find(&categories)
	assert.Len(t, categories, 6)
}

func TestSeedCategories_Idempotent(t *testing.T) {
	db := setupTestDB(t)

	SeedCategories(db)
	SeedCategories(db)

	var count int64
	db.Model(&models.Category{}).Count(&count)
	assert.Equal(t, int64(6), count)
}

func TestSeedTags(t *testing.T) {
	db := setupTestDB(t)

	err := SeedTags(db)
	require.NoError(t, err)

	var tags []models.Tag
	db.Find(&tags)
	assert.Len(t, tags, 12)
}

func TestSeedTags_Idempotent(t *testing.T) {
	db := setupTestDB(t)

	SeedTags(db)
	SeedTags(db)

	var count int64
	db.Model(&models.Tag{}).Count(&count)
	assert.Equal(t, int64(12), count)
}

func TestRunSeeds(t *testing.T) {
	db := setupTestDB(t)

	err := RunSeeds(db)
	require.NoError(t, err)

	var adminCount, catCount, tagCount int64
	db.Model(&models.Admin{}).Count(&adminCount)
	db.Model(&models.Category{}).Count(&catCount)
	db.Model(&models.Tag{}).Count(&tagCount)

	assert.Equal(t, int64(3), adminCount)
	assert.Equal(t, int64(6), catCount)
	assert.Equal(t, int64(12), tagCount)
}

func TestStrPtr(t *testing.T) {
	s := strPtr("test")
	assert.NotNil(t, s)
	assert.Equal(t, "test", *s)
}
