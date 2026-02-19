package handlers

import (
	"net/http"

	"github.com/blogring/backend/internal/models"
	"github.com/gin-gonic/gin"
	slugpkg "github.com/gosimple/slug"
	"gorm.io/gorm"
)

type SeriesHandler struct {
	db *gorm.DB
}

func NewSeriesHandler(db *gorm.DB) *SeriesHandler {
	return &SeriesHandler{db: db}
}

func (h *SeriesHandler) List(c *gin.Context) {
	var series []models.Series
	if err := h.db.Preload("Admin").Preload("Posts", "status = ?", "published").
		Order("created_at DESC").Find(&series).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"series": series})
}

func (h *SeriesHandler) GetBySlug(c *gin.Context) {
	slug := c.Param("slug")

	var series models.Series
	if err := h.db.Preload("Admin").Preload("Posts", func(db *gorm.DB) *gorm.DB {
		return db.Where("status = ?", "published").Order("series_order ASC")
	}).Preload("Posts.Tags").
		Where("slug = ?", slug).First(&series).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "series not found"})
		return
	}

	c.JSON(http.StatusOK, series)
}

func (h *SeriesHandler) Create(c *gin.Context) {
	var req models.CreateSeriesRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	adminID, _ := c.Get("admin_id")
	aid := adminID.(uint64)

	status := req.Status
	if status == "" {
		status = "ongoing"
	}

	series := models.Series{
		Title:   req.Title,
		Slug:    slugpkg.Make(req.Title),
		AdminID: &aid,
		Status:  status,
	}

	if req.Description != "" {
		series.Description = &req.Description
	}
	if req.CoverImage != "" {
		series.CoverImage = &req.CoverImage
	}

	if err := h.db.Create(&series).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, series)
}

func (h *SeriesHandler) Update(c *gin.Context) {
	idStr := c.Param("id")

	var series models.Series
	if err := h.db.First(&series, idStr).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "series not found"})
		return
	}

	var req models.UpdateSeriesRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	updates := map[string]interface{}{}
	if req.Title != "" {
		updates["title"] = req.Title
		updates["slug"] = slugpkg.Make(req.Title)
	}
	if req.Description != "" {
		updates["description"] = req.Description
	}
	if req.CoverImage != "" {
		updates["cover_image"] = req.CoverImage
	}
	if req.Status != "" {
		updates["status"] = req.Status
	}

	if err := h.db.Model(&series).Updates(updates).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, series)
}
