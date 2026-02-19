package handlers

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func TestSearchHandler_Search_MissingParams(t *testing.T) {
	gin.SetMode(gin.TestMode)

	h := &SearchHandler{}
	r := gin.New()
	r.GET("/api/search", h.Search)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/api/search", nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Contains(t, w.Body.String(), "at least one search parameter required")
}
