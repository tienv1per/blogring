package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/alicebob/miniredis/v2"
	"github.com/blogring/backend/internal/services"
	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
)

func TestCacheMiddleware_GETRequest(t *testing.T) {
	gin.SetMode(gin.TestMode)

	mr := miniredis.RunT(t)
	client := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	cache := services.NewCacheService(client)

	r := gin.New()
	r.Use(CacheMiddleware(cache))

	var hasCacheService bool
	r.GET("/api/posts", func(c *gin.Context) {
		_, hasCacheService = c.Get("cache_service")
		c.JSON(200, gin.H{"ok": true})
	})

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/api/posts", nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.True(t, hasCacheService)
}

func TestCacheMiddleware_POSTRequest(t *testing.T) {
	gin.SetMode(gin.TestMode)

	mr := miniredis.RunT(t)
	client := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	cache := services.NewCacheService(client)

	r := gin.New()
	r.Use(CacheMiddleware(cache))

	var hasCacheService bool
	r.POST("/api/posts", func(c *gin.Context) {
		_, hasCacheService = c.Get("cache_service")
		c.JSON(200, gin.H{"ok": true})
	})

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/api/posts", nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.False(t, hasCacheService)
}

func TestCacheMiddleware_AdminRoute(t *testing.T) {
	gin.SetMode(gin.TestMode)

	mr := miniredis.RunT(t)
	client := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	cache := services.NewCacheService(client)

	r := gin.New()
	r.Use(CacheMiddleware(cache))

	var hasCacheService bool
	r.GET("/api/admin/posts", func(c *gin.Context) {
		_, hasCacheService = c.Get("cache_service")
		c.JSON(200, gin.H{"ok": true})
	})

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/api/admin/posts", nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.False(t, hasCacheService)
}
