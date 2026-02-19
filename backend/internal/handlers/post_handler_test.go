package handlers

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/blogring/backend/internal/models"
	"github.com/blogring/backend/internal/services"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func createAdminAndService(t *testing.T) (*models.Admin, *services.PostService, *gin.Engine) {
	db := setupTestDB(t)

	admin := &models.Admin{Username: "poster", DisplayName: "Poster"}
	_ = admin.SetPassword("pass")
	db.Create(admin)

	svc := services.NewPostService(db)
	return admin, svc, gin.New()
}

func TestPostHandler_List(t *testing.T) {
	admin, svc, r := createAdminAndService(t)
	h := NewPostHandler(svc)

	// Create some published posts
	svc.Create(admin.ID, &models.CreatePostRequest{Title: "Post 1", Content: "Content 1", Status: "published"})
	svc.Create(admin.ID, &models.CreatePostRequest{Title: "Post 2", Content: "Content 2", Status: "published"})

	r.GET("/api/posts", h.List)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/api/posts?page=1&page_size=10", nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var result models.PostListResponse
	json.Unmarshal(w.Body.Bytes(), &result)
	assert.Equal(t, int64(2), result.Total)
}

func TestPostHandler_GetBySlug(t *testing.T) {
	admin, svc, r := createAdminAndService(t)
	h := NewPostHandler(svc)

	svc.Create(admin.ID, &models.CreatePostRequest{Title: "Slug Test", Content: "Content"})

	r.GET("/api/posts/:slug", h.GetBySlug)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/api/posts/slug-test", nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}

func TestPostHandler_GetBySlug_NotFound(t *testing.T) {
	_, svc, r := createAdminAndService(t)
	h := NewPostHandler(svc)

	r.GET("/api/posts/:slug", h.GetBySlug)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/api/posts/nonexistent", nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)
}

func TestPostHandler_ListFeatured(t *testing.T) {
	admin, svc, r := createAdminAndService(t)
	h := NewPostHandler(svc)

	svc.Create(admin.ID, &models.CreatePostRequest{Title: "Featured", Content: "Content", Status: "published", Featured: true})

	r.GET("/api/posts/featured", h.ListFeatured)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/api/posts/featured?limit=5", nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}

func TestPostHandler_Create_Success(t *testing.T) {
	admin, svc, r := createAdminAndService(t)
	h := NewPostHandler(svc)

	r.POST("/api/admin/posts", func(c *gin.Context) {
		c.Set("admin_id", admin.ID)
		h.Create(c)
	})

	body, _ := json.Marshal(models.CreatePostRequest{Title: "New Post", Content: "Some content"})
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/api/admin/posts", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)
}

func TestPostHandler_Create_Unauthorized(t *testing.T) {
	_, svc, r := createAdminAndService(t)
	h := NewPostHandler(svc)

	r.POST("/api/admin/posts", h.Create)

	body, _ := json.Marshal(models.CreatePostRequest{Title: "Test", Content: "Content"})
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/api/admin/posts", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestPostHandler_Create_BadRequest(t *testing.T) {
	admin, svc, r := createAdminAndService(t)
	h := NewPostHandler(svc)

	r.POST("/api/admin/posts", func(c *gin.Context) {
		c.Set("admin_id", admin.ID)
		h.Create(c)
	})

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/api/admin/posts", bytes.NewBufferString("bad"))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestPostHandler_Update_Success(t *testing.T) {
	admin, svc, r := createAdminAndService(t)
	h := NewPostHandler(svc)

	post, _ := svc.Create(admin.ID, &models.CreatePostRequest{Title: "Original", Content: "Content"})

	r.PUT("/api/admin/posts/:id", h.Update)

	body, _ := json.Marshal(models.UpdatePostRequest{Title: "Updated"})
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("PUT", fmt.Sprintf("/api/admin/posts/%d", post.ID), bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}

func TestPostHandler_Update_BadID(t *testing.T) {
	_, svc, r := createAdminAndService(t)
	h := NewPostHandler(svc)

	r.PUT("/api/admin/posts/:id", h.Update)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("PUT", "/api/admin/posts/abc", nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestPostHandler_Update_InvalidBody(t *testing.T) {
	admin, svc, r := createAdminAndService(t)
	h := NewPostHandler(svc)

	post, _ := svc.Create(admin.ID, &models.CreatePostRequest{Title: "Post", Content: "Content"})

	r.PUT("/api/admin/posts/:id", h.Update)

	w := httptest.NewRecorder()
	// Send body that will fail ShouldBindJSON (non-JSON)
	req, _ := http.NewRequest("PUT", fmt.Sprintf("/api/admin/posts/%d", post.ID), bytes.NewBufferString("{invalid"))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestPostHandler_Delete_Success(t *testing.T) {
	admin, svc, r := createAdminAndService(t)
	h := NewPostHandler(svc)

	post, _ := svc.Create(admin.ID, &models.CreatePostRequest{Title: "Delete Me", Content: "Content"})

	r.DELETE("/api/admin/posts/:id", h.Delete)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("DELETE", fmt.Sprintf("/api/admin/posts/%d", post.ID), nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}

func TestPostHandler_Delete_BadID(t *testing.T) {
	_, svc, r := createAdminAndService(t)
	h := NewPostHandler(svc)

	r.DELETE("/api/admin/posts/:id", h.Delete)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("DELETE", "/api/admin/posts/abc", nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestPostHandler_GetByID(t *testing.T) {
	admin, svc, r := createAdminAndService(t)
	h := NewPostHandler(svc)

	post, _ := svc.Create(admin.ID, &models.CreatePostRequest{Title: "By ID", Content: "Content"})

	r.GET("/api/admin/posts/:id", h.GetByID)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", fmt.Sprintf("/api/admin/posts/%d", post.ID), nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}

func TestPostHandler_GetByID_NotFound(t *testing.T) {
	_, svc, r := createAdminAndService(t)
	h := NewPostHandler(svc)

	r.GET("/api/admin/posts/:id", h.GetByID)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/api/admin/posts/999", nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)
}

func TestPostHandler_GetByID_BadID(t *testing.T) {
	_, svc, r := createAdminAndService(t)
	h := NewPostHandler(svc)

	r.GET("/api/admin/posts/:id", h.GetByID)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/api/admin/posts/abc", nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestPostHandler_ListByAdmin(t *testing.T) {
	admin, svc, r := createAdminAndService(t)
	h := NewPostHandler(svc)

	svc.Create(admin.ID, &models.CreatePostRequest{Title: "My Post", Content: "Content"})

	r.GET("/api/admin/posts", func(c *gin.Context) {
		c.Set("admin_id", admin.ID)
		h.ListByAdmin(c)
	})

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/api/admin/posts", nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}

func TestPostHandler_ListByAdmin_Unauthorized(t *testing.T) {
	_, svc, r := createAdminAndService(t)
	h := NewPostHandler(svc)

	r.GET("/api/admin/posts", h.ListByAdmin)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/api/admin/posts", nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestPostHandler_GetVersions(t *testing.T) {
	admin, svc, r := createAdminAndService(t)
	h := NewPostHandler(svc)

	post, _ := svc.Create(admin.ID, &models.CreatePostRequest{Title: "Versioned", Content: "Content"})
	svc.CreateVersion(post.ID, "v1 content", "initial")

	r.GET("/api/admin/posts/:id/versions", h.GetVersions)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", fmt.Sprintf("/api/admin/posts/%d/versions", post.ID), nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}

func TestPostHandler_GetVersions_BadID(t *testing.T) {
	_, svc, r := createAdminAndService(t)
	h := NewPostHandler(svc)

	r.GET("/api/admin/posts/:id/versions", h.GetVersions)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/api/admin/posts/abc/versions", nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}
