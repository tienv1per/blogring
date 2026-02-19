package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/blogring/backend/internal/models"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func TestTagHandler_List(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := setupTestDB(t)

	db.Create(&models.Tag{Name: "Go", Slug: "go"})
	db.Create(&models.Tag{Name: "Rust", Slug: "rust"})

	h := NewTagHandler(db)

	r := gin.New()
	r.GET("/api/tags", h.List)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/api/tags", nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var result map[string][]models.Tag
	json.Unmarshal(w.Body.Bytes(), &result)
	assert.Len(t, result["tags"], 2)
}

func TestTagHandler_Create_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := setupTestDB(t)

	h := NewTagHandler(db)
	r := gin.New()
	r.POST("/api/admin/tags", h.Create)

	body, _ := json.Marshal(models.CreateTagRequest{Name: "New Tag", Color: "#FF0000"})
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/api/admin/tags", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)
}

func TestTagHandler_Create_NoColor(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := setupTestDB(t)

	h := NewTagHandler(db)
	r := gin.New()
	r.POST("/api/admin/tags", h.Create)

	body, _ := json.Marshal(models.CreateTagRequest{Name: "No Color"})
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/api/admin/tags", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)
}

func TestTagHandler_Create_InvalidBody(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := setupTestDB(t)

	h := NewTagHandler(db)
	r := gin.New()
	r.POST("/api/admin/tags", h.Create)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/api/admin/tags", bytes.NewBufferString("bad"))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestCategoryHandler_List(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := setupTestDB(t)

	db.Create(&models.Category{Name: "Cat 1", Slug: "cat-1"})
	db.Create(&models.Category{Name: "Cat 2", Slug: "cat-2"})

	h := NewCategoryHandler(db)

	r := gin.New()
	r.GET("/api/categories", h.List)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/api/categories", nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var result map[string][]models.Category
	json.Unmarshal(w.Body.Bytes(), &result)
	assert.Len(t, result["categories"], 2)
}

func TestCategoryHandler_Create_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := setupTestDB(t)

	h := NewCategoryHandler(db)
	r := gin.New()
	r.POST("/api/admin/categories", h.Create)

	body, _ := json.Marshal(models.CreateCategoryRequest{Name: "New Cat", Description: "Desc", Icon: "🔧"})
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/api/admin/categories", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)
}

func TestCategoryHandler_Create_MinimalFields(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := setupTestDB(t)

	h := NewCategoryHandler(db)
	r := gin.New()
	r.POST("/api/admin/categories", h.Create)

	body, _ := json.Marshal(models.CreateCategoryRequest{Name: "Minimal"})
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/api/admin/categories", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)
}

func TestCategoryHandler_Create_InvalidBody(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := setupTestDB(t)

	h := NewCategoryHandler(db)
	r := gin.New()
	r.POST("/api/admin/categories", h.Create)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/api/admin/categories", bytes.NewBufferString("bad"))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}
