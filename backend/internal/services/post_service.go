package services

import (
	"errors"
	"math"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/blogring/backend/internal/models"
	slugpkg "github.com/gosimple/slug"
	"gorm.io/gorm"
)

type PostService struct {
	db *gorm.DB
}

func NewPostService(db *gorm.DB) *PostService {
	return &PostService{db: db}
}

func (s *PostService) Create(adminID uint64, req *models.CreatePostRequest) (*models.Post, error) {
	postSlug := slugpkg.Make(req.Title)

	// Ensure unique slug
	var count int64
	s.db.Model(&models.Post{}).Where("slug = ?", postSlug).Count(&count)
	if count > 0 {
		postSlug = postSlug + "-" + time.Now().Format("20060102150405")
	}

	difficulty := req.Difficulty
	if difficulty == "" {
		difficulty = "intermediate"
	}

	status := req.Status
	if status == "" {
		status = "draft"
	}

	readingTime := estimateReadingTime(req.Content)

	post := &models.Post{
		Title:       req.Title,
		Slug:        postSlug,
		Content:     req.Content,
		AdminID:     adminID,
		Difficulty:  difficulty,
		Status:      status,
		Featured:    req.Featured,
		ReadingTime: &readingTime,
	}

	if req.Subtitle != "" {
		post.Subtitle = &req.Subtitle
	}
	if req.Excerpt != "" {
		post.Excerpt = &req.Excerpt
	}
	if req.ContentHTML != "" {
		post.ContentHTML = &req.ContentHTML
	}
	if req.CoverImage != "" {
		post.CoverImage = &req.CoverImage
	}
	if req.CategoryID != nil {
		post.CategoryID = req.CategoryID
	}
	if req.SeriesID != nil {
		post.SeriesID = req.SeriesID
	}
	if req.SeriesOrder != nil {
		post.SeriesOrder = req.SeriesOrder
	}

	if status == "published" {
		now := time.Now()
		post.PublishedAt = &now
	}

	if err := s.db.Create(post).Error; err != nil {
		return nil, err
	}

	// Attach tags
	if len(req.TagIDs) > 0 {
		var tags []models.Tag
		s.db.Where("id IN ?", req.TagIDs).Find(&tags)
		if err := s.db.Model(post).Association("Tags").Replace(tags); err != nil {
			return nil, err
		}
	}

	// Reload with associations
	return s.GetByID(post.ID)
}

func (s *PostService) Update(id uint64, req *models.UpdatePostRequest) (*models.Post, error) {
	var post models.Post
	if err := s.db.First(&post, id).Error; err != nil {
		return nil, err
	}

	updates := map[string]interface{}{}

	if req.Title != "" {
		updates["title"] = req.Title
		updates["slug"] = slugpkg.Make(req.Title)
	}
	if req.Content != "" {
		updates["content"] = req.Content
		rt := estimateReadingTime(req.Content)
		updates["reading_time"] = rt
	}
	if req.ContentHTML != "" {
		updates["content_html"] = req.ContentHTML
	}
	if req.Subtitle != "" {
		updates["subtitle"] = req.Subtitle
	}
	if req.Excerpt != "" {
		updates["excerpt"] = req.Excerpt
	}
	if req.CoverImage != "" {
		updates["cover_image"] = req.CoverImage
	}
	if req.Difficulty != "" {
		updates["difficulty"] = req.Difficulty
	}
	if req.Status != "" {
		updates["status"] = req.Status
		if req.Status == "published" && post.PublishedAt == nil {
			now := time.Now()
			updates["published_at"] = now
		}
	}
	if req.Featured != nil {
		updates["featured"] = *req.Featured
	}
	if req.MetaTitle != "" {
		updates["meta_title"] = req.MetaTitle
	}
	if req.MetaDescription != "" {
		updates["meta_description"] = req.MetaDescription
	}
	if req.CategoryID != nil {
		updates["category_id"] = req.CategoryID
	}
	if req.SeriesID != nil {
		updates["series_id"] = req.SeriesID
	}
	if req.SeriesOrder != nil {
		updates["series_order"] = req.SeriesOrder
	}

	if len(updates) > 0 {
		if err := s.db.Model(&post).Updates(updates).Error; err != nil {
			return nil, err
		}
	}

	// Update tags
	if req.TagIDs != nil {
		var tags []models.Tag
		if len(req.TagIDs) > 0 {
			s.db.Where("id IN ?", req.TagIDs).Find(&tags)
		}
		if err := s.db.Model(&post).Association("Tags").Replace(tags); err != nil {
			return nil, err
		}
	}

	return s.GetByID(id)
}

func (s *PostService) Delete(id uint64) error {
	// Delete associations first
	var post models.Post
	if err := s.db.First(&post, id).Error; err != nil {
		return err
	}

	if err := s.db.Model(&post).Association("Tags").Clear(); err != nil {
		return err
	}

	// Delete related records
	s.db.Where("post_id = ?", id).Delete(&models.Reference{})
	s.db.Where("post_id = ?", id).Delete(&models.PostVersion{})

	return s.db.Delete(&models.Post{}, id).Error
}

func (s *PostService) GetByID(id uint64) (*models.Post, error) {
	var post models.Post
	if err := s.db.Preload("Admin").Preload("Category").Preload("Series").Preload("Tags").
		First(&post, id).Error; err != nil {
		return nil, err
	}
	return &post, nil
}

func (s *PostService) GetBySlug(slug string) (*models.Post, error) {
	var post models.Post
	if err := s.db.Preload("Admin").Preload("Category").Preload("Series").Preload("Tags").
		Where("slug = ?", slug).First(&post).Error; err != nil {
		return nil, err
	}

	// Increment view count
	s.db.Model(&post).UpdateColumn("view_count", gorm.Expr("view_count + 1"))

	return &post, nil
}

func (s *PostService) List(page, pageSize int, status, category, tag, seriesSlug, difficulty string) (*models.PostListResponse, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 50 {
		pageSize = 10
	}

	query := s.db.Model(&models.Post{}).Preload("Admin").Preload("Category").Preload("Tags")

	if status != "" {
		query = query.Where("posts.status = ?", status)
	} else {
		query = query.Where("posts.status = ?", "published")
	}

	if difficulty != "" {
		query = query.Where("posts.difficulty = ?", difficulty)
	}

	if category != "" {
		query = query.Joins("JOIN categories ON categories.id = posts.category_id").
			Where("categories.slug = ?", category)
	}

	if tag != "" {
		query = query.Joins("JOIN post_tags ON post_tags.post_id = posts.id").
			Joins("JOIN tags ON tags.id = post_tags.tag_id").
			Where("tags.slug = ?", tag)
	}

	if seriesSlug != "" {
		query = query.Joins("JOIN series ON series.id = posts.series_id").
			Where("series.slug = ?", seriesSlug)
	}

	var total int64
	query.Count(&total)

	var posts []models.Post
	offset := (page - 1) * pageSize
	if err := query.Order("posts.published_at DESC, posts.created_at DESC").
		Offset(offset).Limit(pageSize).Find(&posts).Error; err != nil {
		return nil, err
	}

	totalPage := int(math.Ceil(float64(total) / float64(pageSize)))

	return &models.PostListResponse{
		Posts:     posts,
		Total:     total,
		Page:      page,
		PageSize:  pageSize,
		TotalPage: totalPage,
	}, nil
}

func (s *PostService) ListFeatured(limit int) ([]models.Post, error) {
	if limit < 1 {
		limit = 5
	}

	var posts []models.Post
	if err := s.db.Preload("Admin").Preload("Category").Preload("Tags").
		Where("featured = ? AND status = ?", true, "published").
		Order("published_at DESC").
		Limit(limit).Find(&posts).Error; err != nil {
		return nil, err
	}
	return posts, nil
}

func (s *PostService) ListByAdmin(page, pageSize int, adminID uint64, status string) (*models.PostListResponse, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 50 {
		pageSize = 10
	}

	query := s.db.Model(&models.Post{}).Preload("Category").Preload("Tags").
		Where("admin_id = ?", adminID)

	if status != "" {
		query = query.Where("status = ?", status)
	}

	var total int64
	query.Count(&total)

	var posts []models.Post
	offset := (page - 1) * pageSize
	if err := query.Order("updated_at DESC").
		Offset(offset).Limit(pageSize).Find(&posts).Error; err != nil {
		return nil, err
	}

	totalPage := int(math.Ceil(float64(total) / float64(pageSize)))

	return &models.PostListResponse{
		Posts:     posts,
		Total:     total,
		Page:      page,
		PageSize:  pageSize,
		TotalPage: totalPage,
	}, nil
}

func (s *PostService) IncrementViewCount(id uint64) error {
	return s.db.Model(&models.Post{}).Where("id = ?", id).
		UpdateColumn("view_count", gorm.Expr("view_count + 1")).Error
}

func (s *PostService) GetReferences(postID uint64) ([]models.Reference, error) {
	var refs []models.Reference
	if err := s.db.Where("post_id = ?", postID).
		Order("sort_order ASC").Find(&refs).Error; err != nil {
		return nil, err
	}
	return refs, nil
}

func (s *PostService) GetVersions(postID uint64) ([]models.PostVersion, error) {
	var versions []models.PostVersion
	if err := s.db.Where("post_id = ?", postID).
		Order("version DESC").Find(&versions).Error; err != nil {
		return nil, err
	}
	return versions, nil
}

func (s *PostService) CreateVersion(postID uint64, content, changeLog string) (*models.PostVersion, error) {
	var lastVersion models.PostVersion
	result := s.db.Where("post_id = ?", postID).Order("version DESC").First(&lastVersion)

	nextVersion := 1
	if result.Error == nil {
		nextVersion = lastVersion.Version + 1
	} else if !errors.Is(result.Error, gorm.ErrRecordNotFound) {
		return nil, result.Error
	}

	version := &models.PostVersion{
		PostID:  postID,
		Version: nextVersion,
		Content: content,
	}
	if changeLog != "" {
		version.ChangeLog = &changeLog
	}

	if err := s.db.Create(version).Error; err != nil {
		return nil, err
	}

	return version, nil
}

func estimateReadingTime(content string) int {
	words := len(strings.Fields(content))
	chars := utf8.RuneCountInString(content)

	// Approximate: English ~200 WPM, mixed content with code
	// Use chars/1000 as a fallback for non-whitespace-separated languages
	readTime := int(math.Ceil(float64(words) / 200.0))
	if readTime < 1 && chars > 200 {
		readTime = int(math.Ceil(float64(chars) / 1000.0))
	}
	if readTime < 1 {
		readTime = 1
	}
	return readTime
}
