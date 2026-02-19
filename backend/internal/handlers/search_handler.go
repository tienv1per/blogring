package handlers

import (
	"net/http"
	"strconv"

	"github.com/blogring/backend/internal/services"
	"github.com/gin-gonic/gin"
)

type SearchHandler struct {
	searchService *services.SearchService
}

func NewSearchHandler(searchService *services.SearchService) *SearchHandler {
	return &SearchHandler{searchService: searchService}
}

func (h *SearchHandler) Search(c *gin.Context) {
	query := c.Query("q")
	tags := c.Query("tags")
	category := c.Query("category")
	difficulty := c.Query("difficulty")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "10"))

	if query == "" && tags == "" && category == "" && difficulty == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "at least one search parameter required"})
		return
	}

	result, err := h.searchService.Search(c.Request.Context(), query, tags, category, difficulty, page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, result)
}
