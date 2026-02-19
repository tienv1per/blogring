package services

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestValidateImageType_Valid(t *testing.T) {
	validTypes := []string{"image/jpeg", "image/png", "image/gif", "image/webp", "image/svg+xml"}
	for _, ct := range validTypes {
		t.Run(ct, func(t *testing.T) {
			assert.True(t, ValidateImageType(ct))
		})
	}
}

func TestValidateImageType_Invalid(t *testing.T) {
	invalidTypes := []string{"image/bmp", "application/pdf", "text/plain", "video/mp4", ""}
	for _, ct := range invalidTypes {
		t.Run(ct, func(t *testing.T) {
			assert.False(t, ValidateImageType(ct))
		})
	}
}

func TestValidateImageSize_Valid(t *testing.T) {
	assert.True(t, ValidateImageSize(1))
	assert.True(t, ValidateImageSize(1024))
	assert.True(t, ValidateImageSize(5*1024*1024))
	assert.True(t, ValidateImageSize(10*1024*1024))
}

func TestValidateImageSize_Invalid(t *testing.T) {
	assert.False(t, ValidateImageSize(0))
	assert.False(t, ValidateImageSize(-1))
	assert.False(t, ValidateImageSize(10*1024*1024+1))
	assert.False(t, ValidateImageSize(100*1024*1024))
}

func TestMaxImageSize(t *testing.T) {
	assert.Equal(t, 10*1024*1024, MaxImageSize)
}
