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

func TestSeriesHandler_List(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := setupTestDB(t)

	db.Create(&models.Series{Title: "Raft Series", Slug: "raft-series"})

	h := NewSeriesHandler(db)
	r := gin.New()
	r.GET("/api/series", h.List)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/api/series", nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}

func TestSeriesHandler_GetBySlug_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := setupTestDB(t)

	db.Create(&models.Series{Title: "Raft Series", Slug: "raft-series"})

	h := NewSeriesHandler(db)
	r := gin.New()
	r.GET("/api/series/:slug", h.GetBySlug)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/api/series/raft-series", nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}

func TestSeriesHandler_GetBySlug_NotFound(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := setupTestDB(t)

	h := NewSeriesHandler(db)
	r := gin.New()
	r.GET("/api/series/:slug", h.GetBySlug)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/api/series/nonexistent", nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)
}

func TestSeriesHandler_Create_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := setupTestDB(t)

	admin := &models.Admin{Username: "admin", DisplayName: "Admin"}
	_ = admin.SetPassword("pass")
	db.Create(admin)

	h := NewSeriesHandler(db)
	r := gin.New()
	r.POST("/api/admin/series", func(c *gin.Context) {
		c.Set("admin_id", admin.ID)
		h.Create(c)
	})

	body, _ := json.Marshal(models.CreateSeriesRequest{
		Title:       "New Series",
		Description: "A series description",
		Status:      "ongoing",
	})
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/api/admin/series", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)
}

func TestSeriesHandler_Create_MinimalFields(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := setupTestDB(t)

	admin := &models.Admin{Username: "admin", DisplayName: "Admin"}
	_ = admin.SetPassword("pass")
	db.Create(admin)

	h := NewSeriesHandler(db)
	r := gin.New()
	r.POST("/api/admin/series", func(c *gin.Context) {
		c.Set("admin_id", admin.ID)
		h.Create(c)
	})

	body, _ := json.Marshal(models.CreateSeriesRequest{Title: "Minimal"})
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/api/admin/series", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)
}

func TestSeriesHandler_Create_InvalidBody(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := setupTestDB(t)

	admin := &models.Admin{Username: "admin", DisplayName: "Admin"}
	_ = admin.SetPassword("pass")
	db.Create(admin)

	h := NewSeriesHandler(db)
	r := gin.New()
	r.POST("/api/admin/series", func(c *gin.Context) {
		c.Set("admin_id", admin.ID)
		h.Create(c)
	})

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/api/admin/series", bytes.NewBufferString("bad"))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestSeriesHandler_Update_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := setupTestDB(t)

	series := &models.Series{Title: "Original", Slug: "original"}
	db.Create(series)

	h := NewSeriesHandler(db)
	r := gin.New()
	r.PUT("/api/admin/series/:id", h.Update)

	body, _ := json.Marshal(models.UpdateSeriesRequest{Title: "Updated", Description: "New desc", Status: "completed"})
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("PUT", "/api/admin/series/1", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}

func TestSeriesHandler_Update_NotFound(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := setupTestDB(t)

	h := NewSeriesHandler(db)
	r := gin.New()
	r.PUT("/api/admin/series/:id", h.Update)

	body, _ := json.Marshal(models.UpdateSeriesRequest{Title: "X"})
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("PUT", "/api/admin/series/999", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)
}

func TestSeriesHandler_Update_InvalidBody(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := setupTestDB(t)

	db.Create(&models.Series{Title: "Series", Slug: "series"})

	h := NewSeriesHandler(db)
	r := gin.New()
	r.PUT("/api/admin/series/:id", h.Update)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("PUT", "/api/admin/series/1", bytes.NewBufferString("bad"))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestSeriesHandler_Create_WithCoverImage(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := setupTestDB(t)

	admin := &models.Admin{Username: "admin", DisplayName: "Admin"}
	_ = admin.SetPassword("pass")
	db.Create(admin)

	h := NewSeriesHandler(db)
	r := gin.New()
	r.POST("/api/admin/series", func(c *gin.Context) {
		c.Set("admin_id", admin.ID)
		h.Create(c)
	})

	body, _ := json.Marshal(models.CreateSeriesRequest{
		Title:      "With Cover",
		CoverImage: "http://example.com/cover.jpg",
	})
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/api/admin/series", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)
}

func TestSeriesHandler_Update_WithCoverImage(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := setupTestDB(t)

	db.Create(&models.Series{Title: "Series", Slug: "series"})

	h := NewSeriesHandler(db)
	r := gin.New()
	r.PUT("/api/admin/series/:id", h.Update)

	body, _ := json.Marshal(models.UpdateSeriesRequest{CoverImage: "http://example.com/new.jpg"})
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("PUT", "/api/admin/series/1", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}
