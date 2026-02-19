package middleware

import (
	"net/http"

	"github.com/blogring/backend/internal/services"
	"github.com/gin-gonic/gin"
)

func CacheMiddleware(cache *services.CacheService) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Only cache GET requests
		if c.Request.Method != http.MethodGet {
			c.Next()
			return
		}

		// Skip caching for admin routes
		if len(c.Request.URL.Path) > 10 && c.Request.URL.Path[:11] == "/api/admin/" {
			c.Next()
			return
		}

		c.Set("cache_service", cache)
		c.Next()
	}
}
