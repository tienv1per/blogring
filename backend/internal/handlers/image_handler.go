package handlers

import (
	"net/http"

	"github.com/blogring/backend/internal/services"
	"github.com/gin-gonic/gin"
)

type ImageHandler struct {
	imageService *services.ImageService
}

func NewImageHandler(imageService *services.ImageService) *ImageHandler {
	return &ImageHandler{imageService: imageService}
}

func (h *ImageHandler) Upload(c *gin.Context) {
	file, header, err := c.Request.FormFile("image")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "no image file provided"})
		return
	}
	defer file.Close()

	contentType := header.Header.Get("Content-Type")
	if !services.ValidateImageType(contentType) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "unsupported image type"})
		return
	}

	if !services.ValidateImageSize(header.Size) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "image size exceeds 10MB limit"})
		return
	}

	url, err := h.imageService.Upload(c.Request.Context(), file, header.Filename, contentType, header.Size)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to upload image"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"url":      url,
		"filename": header.Filename,
		"size":     header.Size,
	})
}
