package services

import (
	"testing"

	"github.com/blogring/backend/internal/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPostService_Create_Success(t *testing.T) {
	db := setupTestDB(t)

	admin := &models.Admin{Username: "poster", DisplayName: "Poster"}
	_ = admin.SetPassword("pass")
	db.Create(admin)

	tag := &models.Tag{Name: "Go", Slug: "go"}
	db.Create(tag)

	cat := &models.Category{Name: "Systems", Slug: "systems"}
	db.Create(cat)

	svc := NewPostService(db)

	req := &models.CreatePostRequest{
		Title:      "Test Post",
		Content:    "This is a test post with some content about distributed systems.",
		CategoryID: &cat.ID,
		TagIDs:     []uint64{tag.ID},
		Featured:   true,
	}

	post, err := svc.Create(admin.ID, req)
	require.NoError(t, err)
	assert.Equal(t, "Test Post", post.Title)
	assert.Equal(t, "test-post", post.Slug)
	assert.Equal(t, "draft", post.Status)
	assert.Equal(t, "intermediate", post.Difficulty)
	assert.True(t, post.Featured)
	assert.NotNil(t, post.ReadingTime)
	assert.Len(t, post.Tags, 1)
}

func TestPostService_Create_Published(t *testing.T) {
	db := setupTestDB(t)

	admin := &models.Admin{Username: "poster", DisplayName: "Poster"}
	_ = admin.SetPassword("pass")
	db.Create(admin)

	svc := NewPostService(db)

	req := &models.CreatePostRequest{
		Title:   "Published Post",
		Content: "Published content here.",
		Status:  "published",
	}

	post, err := svc.Create(admin.ID, req)
	require.NoError(t, err)
	assert.Equal(t, "published", post.Status)
	assert.NotNil(t, post.PublishedAt)
}

func TestPostService_Create_WithAllFields(t *testing.T) {
	db := setupTestDB(t)

	admin := &models.Admin{Username: "poster", DisplayName: "Poster"}
	_ = admin.SetPassword("pass")
	db.Create(admin)

	series := &models.Series{Title: "Test Series", Slug: "test-series"}
	db.Create(series)

	svc := NewPostService(db)
	order := 1

	req := &models.CreatePostRequest{
		Title:       "Full Post",
		Subtitle:    "A subtitle",
		Excerpt:     "An excerpt",
		Content:     "Full content here",
		ContentHTML: "<p>Full content here</p>",
		CoverImage:  "http://example.com/img.jpg",
		SeriesID:    &series.ID,
		SeriesOrder: &order,
		Difficulty:  "expert",
		Status:      "draft",
	}

	post, err := svc.Create(admin.ID, req)
	require.NoError(t, err)
	assert.NotNil(t, post.Subtitle)
	assert.NotNil(t, post.Excerpt)
	assert.NotNil(t, post.ContentHTML)
	assert.NotNil(t, post.CoverImage)
	assert.NotNil(t, post.SeriesID)
	assert.NotNil(t, post.SeriesOrder)
	assert.Equal(t, "expert", post.Difficulty)
}

func TestPostService_Create_DuplicateSlug(t *testing.T) {
	db := setupTestDB(t)

	admin := &models.Admin{Username: "poster", DisplayName: "Poster"}
	_ = admin.SetPassword("pass")
	db.Create(admin)

	svc := NewPostService(db)

	// Create first post
	req1 := &models.CreatePostRequest{Title: "Same Title", Content: "Content 1"}
	post1, err := svc.Create(admin.ID, req1)
	require.NoError(t, err)
	assert.Equal(t, "same-title", post1.Slug)

	// Create second post with same title - should have timestamped slug
	req2 := &models.CreatePostRequest{Title: "Same Title", Content: "Content 2"}
	post2, err := svc.Create(admin.ID, req2)
	require.NoError(t, err)
	assert.NotEqual(t, post1.Slug, post2.Slug)
	assert.Contains(t, post2.Slug, "same-title-")
}

func TestPostService_Update_Success(t *testing.T) {
	db := setupTestDB(t)

	admin := &models.Admin{Username: "poster", DisplayName: "Poster"}
	_ = admin.SetPassword("pass")
	db.Create(admin)

	svc := NewPostService(db)

	req := &models.CreatePostRequest{Title: "Original", Content: "Content"}
	post, err := svc.Create(admin.ID, req)
	require.NoError(t, err)

	featured := true
	updateReq := &models.UpdatePostRequest{
		Title:           "Updated",
		Content:         "Updated content with more words to change reading time",
		Subtitle:        "New subtitle",
		Excerpt:         "New excerpt",
		ContentHTML:     "<p>Updated</p>",
		CoverImage:      "http://example.com/new.jpg",
		Difficulty:      "advanced",
		Status:          "published",
		Featured:        &featured,
		MetaTitle:       "SEO Title",
		MetaDescription: "SEO Description",
	}

	updated, err := svc.Update(post.ID, updateReq)
	require.NoError(t, err)
	assert.Equal(t, "Updated", updated.Title)
	assert.Equal(t, "published", updated.Status)
	assert.NotNil(t, updated.PublishedAt)
}

func TestPostService_Update_WithTags(t *testing.T) {
	db := setupTestDB(t)

	admin := &models.Admin{Username: "poster", DisplayName: "Poster"}
	_ = admin.SetPassword("pass")
	db.Create(admin)

	tag1 := &models.Tag{Name: "Tag1", Slug: "tag1"}
	tag2 := &models.Tag{Name: "Tag2", Slug: "tag2"}
	db.Create(tag1)
	db.Create(tag2)

	svc := NewPostService(db)

	req := &models.CreatePostRequest{Title: "Tagged", Content: "Content", TagIDs: []uint64{tag1.ID}}
	post, _ := svc.Create(admin.ID, req)

	updateReq := &models.UpdatePostRequest{TagIDs: []uint64{tag2.ID}}
	updated, err := svc.Update(post.ID, updateReq)
	require.NoError(t, err)
	assert.Len(t, updated.Tags, 1)
	assert.Equal(t, "Tag2", updated.Tags[0].Name)
}

func TestPostService_Update_ClearTags(t *testing.T) {
	db := setupTestDB(t)

	admin := &models.Admin{Username: "poster", DisplayName: "Poster"}
	_ = admin.SetPassword("pass")
	db.Create(admin)

	tag := &models.Tag{Name: "Tag", Slug: "tag"}
	db.Create(tag)

	svc := NewPostService(db)

	req := &models.CreatePostRequest{Title: "Tagged", Content: "Content", TagIDs: []uint64{tag.ID}}
	post, _ := svc.Create(admin.ID, req)

	updateReq := &models.UpdatePostRequest{TagIDs: []uint64{}}
	updated, err := svc.Update(post.ID, updateReq)
	require.NoError(t, err)
	assert.Empty(t, updated.Tags)
}

func TestPostService_Update_NotFound(t *testing.T) {
	db := setupTestDB(t)
	svc := NewPostService(db)

	_, err := svc.Update(999, &models.UpdatePostRequest{Title: "X"})
	assert.Error(t, err)
}

func TestPostService_Update_WithCategoryAndSeries(t *testing.T) {
	db := setupTestDB(t)

	admin := &models.Admin{Username: "poster", DisplayName: "Poster"}
	_ = admin.SetPassword("pass")
	db.Create(admin)

	cat := &models.Category{Name: "Cat", Slug: "cat"}
	db.Create(cat)

	series := &models.Series{Title: "Series", Slug: "series"}
	db.Create(series)

	svc := NewPostService(db)

	req := &models.CreatePostRequest{Title: "Post", Content: "Content"}
	post, _ := svc.Create(admin.ID, req)

	order := 2
	updateReq := &models.UpdatePostRequest{
		CategoryID:  &cat.ID,
		SeriesID:    &series.ID,
		SeriesOrder: &order,
	}

	updated, err := svc.Update(post.ID, updateReq)
	require.NoError(t, err)
	assert.NotNil(t, updated.CategoryID)
}

func TestPostService_Delete_Success(t *testing.T) {
	db := setupTestDB(t)

	admin := &models.Admin{Username: "poster", DisplayName: "Poster"}
	_ = admin.SetPassword("pass")
	db.Create(admin)

	tag := &models.Tag{Name: "Tag", Slug: "tag"}
	db.Create(tag)

	svc := NewPostService(db)

	req := &models.CreatePostRequest{Title: "Delete Me", Content: "Content", TagIDs: []uint64{tag.ID}}
	post, _ := svc.Create(admin.ID, req)

	// Create a reference and version
	db.Create(&models.Reference{PostID: post.ID, RefKey: "ref1", Title: "Ref"})
	db.Create(&models.PostVersion{PostID: post.ID, Version: 1, Content: "v1"})

	err := svc.Delete(post.ID)
	require.NoError(t, err)

	// Verify deleted
	_, err = svc.GetByID(post.ID)
	assert.Error(t, err)
}

func TestPostService_Delete_NotFound(t *testing.T) {
	db := setupTestDB(t)
	svc := NewPostService(db)

	err := svc.Delete(999)
	assert.Error(t, err)
}

func TestPostService_GetByID_Success(t *testing.T) {
	db := setupTestDB(t)

	admin := &models.Admin{Username: "poster", DisplayName: "Poster"}
	_ = admin.SetPassword("pass")
	db.Create(admin)

	svc := NewPostService(db)

	req := &models.CreatePostRequest{Title: "Find Me", Content: "Content"}
	post, _ := svc.Create(admin.ID, req)

	found, err := svc.GetByID(post.ID)
	require.NoError(t, err)
	assert.Equal(t, "Find Me", found.Title)
}

func TestPostService_GetByID_NotFound(t *testing.T) {
	db := setupTestDB(t)
	svc := NewPostService(db)

	_, err := svc.GetByID(999)
	assert.Error(t, err)
}

func TestPostService_GetBySlug_Success(t *testing.T) {
	db := setupTestDB(t)

	admin := &models.Admin{Username: "poster", DisplayName: "Poster"}
	_ = admin.SetPassword("pass")
	db.Create(admin)

	svc := NewPostService(db)

	req := &models.CreatePostRequest{Title: "Slug Post", Content: "Content"}
	_, err := svc.Create(admin.ID, req)
	require.NoError(t, err)

	found, err := svc.GetBySlug("slug-post")
	require.NoError(t, err)
	assert.Equal(t, "Slug Post", found.Title)
}

func TestPostService_GetBySlug_NotFound(t *testing.T) {
	db := setupTestDB(t)
	svc := NewPostService(db)

	_, err := svc.GetBySlug("nonexistent")
	assert.Error(t, err)
}

func TestPostService_List_DefaultParams(t *testing.T) {
	db := setupTestDB(t)

	admin := &models.Admin{Username: "poster", DisplayName: "Poster"}
	_ = admin.SetPassword("pass")
	db.Create(admin)

	svc := NewPostService(db)

	// Create published posts
	for i := 0; i < 3; i++ {
		req := &models.CreatePostRequest{
			Title:   "Post " + string(rune('A'+i)),
			Content: "Content " + string(rune('A'+i)),
			Status:  "published",
		}
		_, err := svc.Create(admin.ID, req)
		require.NoError(t, err)
	}

	result, err := svc.List(1, 10, "", "", "", "", "")
	require.NoError(t, err)
	assert.Equal(t, int64(3), result.Total)
	assert.Equal(t, 3, len(result.Posts))
	assert.Equal(t, 1, result.Page)
	assert.Equal(t, 10, result.PageSize)
}

func TestPostService_List_WithPagination(t *testing.T) {
	db := setupTestDB(t)

	admin := &models.Admin{Username: "poster", DisplayName: "Poster"}
	_ = admin.SetPassword("pass")
	db.Create(admin)

	svc := NewPostService(db)

	for i := 0; i < 5; i++ {
		req := &models.CreatePostRequest{
			Title:   "Post " + string(rune('A'+i)),
			Content: "Content",
			Status:  "published",
		}
		svc.Create(admin.ID, req)
	}

	result, err := svc.List(1, 2, "", "", "", "", "")
	require.NoError(t, err)
	assert.Equal(t, int64(5), result.Total)
	assert.Equal(t, 2, len(result.Posts))
	assert.Equal(t, 3, result.TotalPage)
}

func TestPostService_List_InvalidParams(t *testing.T) {
	db := setupTestDB(t)
	svc := NewPostService(db)

	// Negative page and pageSize should be normalized
	result, err := svc.List(-1, 0, "", "", "", "", "")
	require.NoError(t, err)
	assert.Equal(t, 1, result.Page)
	assert.Equal(t, 10, result.PageSize)
}

func TestPostService_List_FilterByStatus(t *testing.T) {
	db := setupTestDB(t)

	admin := &models.Admin{Username: "poster", DisplayName: "Poster"}
	_ = admin.SetPassword("pass")
	db.Create(admin)

	svc := NewPostService(db)

	svc.Create(admin.ID, &models.CreatePostRequest{Title: "Draft", Content: "Content"})
	svc.Create(admin.ID, &models.CreatePostRequest{Title: "Published", Content: "Content", Status: "published"})

	result, err := svc.List(1, 10, "draft", "", "", "", "")
	require.NoError(t, err)
	assert.Equal(t, int64(1), result.Total)
}

func TestPostService_List_FilterByDifficulty(t *testing.T) {
	db := setupTestDB(t)

	admin := &models.Admin{Username: "poster", DisplayName: "Poster"}
	_ = admin.SetPassword("pass")
	db.Create(admin)

	svc := NewPostService(db)

	svc.Create(admin.ID, &models.CreatePostRequest{Title: "Adv", Content: "Content", Status: "published", Difficulty: "advanced"})
	svc.Create(admin.ID, &models.CreatePostRequest{Title: "Begin", Content: "Content", Status: "published", Difficulty: "beginner"})

	result, err := svc.List(1, 10, "", "", "", "", "advanced")
	require.NoError(t, err)
	assert.Equal(t, int64(1), result.Total)
}

func TestPostService_List_FilterByCategory(t *testing.T) {
	db := setupTestDB(t)

	admin := &models.Admin{Username: "poster", DisplayName: "Poster"}
	_ = admin.SetPassword("pass")
	db.Create(admin)

	cat := &models.Category{Name: "Systems", Slug: "systems"}
	db.Create(cat)

	svc := NewPostService(db)

	svc.Create(admin.ID, &models.CreatePostRequest{Title: "Cat Post", Content: "Content", Status: "published", CategoryID: &cat.ID})
	svc.Create(admin.ID, &models.CreatePostRequest{Title: "No Cat", Content: "Content", Status: "published"})

	result, err := svc.List(1, 10, "", "systems", "", "", "")
	require.NoError(t, err)
	assert.Equal(t, int64(1), result.Total)
}

func TestPostService_List_FilterByTag(t *testing.T) {
	db := setupTestDB(t)

	admin := &models.Admin{Username: "poster", DisplayName: "Poster"}
	_ = admin.SetPassword("pass")
	db.Create(admin)

	tag := &models.Tag{Name: "Go", Slug: "go"}
	db.Create(tag)

	svc := NewPostService(db)

	svc.Create(admin.ID, &models.CreatePostRequest{Title: "Tagged", Content: "Content", Status: "published", TagIDs: []uint64{tag.ID}})
	svc.Create(admin.ID, &models.CreatePostRequest{Title: "Untagged", Content: "Content", Status: "published"})

	result, err := svc.List(1, 10, "", "", "go", "", "")
	require.NoError(t, err)
	assert.Equal(t, int64(1), result.Total)
}

func TestPostService_List_FilterBySeries(t *testing.T) {
	db := setupTestDB(t)

	admin := &models.Admin{Username: "poster", DisplayName: "Poster"}
	_ = admin.SetPassword("pass")
	db.Create(admin)

	series := &models.Series{Title: "Raft Series", Slug: "raft-series"}
	db.Create(series)

	svc := NewPostService(db)

	svc.Create(admin.ID, &models.CreatePostRequest{Title: "In Series", Content: "Content", Status: "published", SeriesID: &series.ID})
	svc.Create(admin.ID, &models.CreatePostRequest{Title: "Not In Series", Content: "Content", Status: "published"})

	result, err := svc.List(1, 10, "", "", "", "raft-series", "")
	require.NoError(t, err)
	assert.Equal(t, int64(1), result.Total)
}

func TestPostService_ListFeatured(t *testing.T) {
	db := setupTestDB(t)

	admin := &models.Admin{Username: "poster", DisplayName: "Poster"}
	_ = admin.SetPassword("pass")
	db.Create(admin)

	svc := NewPostService(db)

	svc.Create(admin.ID, &models.CreatePostRequest{Title: "Featured", Content: "Content", Status: "published", Featured: true})
	svc.Create(admin.ID, &models.CreatePostRequest{Title: "Not Featured", Content: "Content", Status: "published"})

	posts, err := svc.ListFeatured(5)
	require.NoError(t, err)
	assert.Len(t, posts, 1)
	assert.Equal(t, "Featured", posts[0].Title)
}

func TestPostService_ListFeatured_DefaultLimit(t *testing.T) {
	db := setupTestDB(t)
	svc := NewPostService(db)

	posts, err := svc.ListFeatured(0)
	require.NoError(t, err)
	assert.Len(t, posts, 0)
}

func TestPostService_ListByAdmin(t *testing.T) {
	db := setupTestDB(t)

	admin1 := &models.Admin{Username: "admin1", DisplayName: "Admin 1"}
	_ = admin1.SetPassword("pass")
	db.Create(admin1)

	admin2 := &models.Admin{Username: "admin2", DisplayName: "Admin 2"}
	_ = admin2.SetPassword("pass")
	db.Create(admin2)

	svc := NewPostService(db)

	svc.Create(admin1.ID, &models.CreatePostRequest{Title: "Admin1 Post", Content: "Content"})
	svc.Create(admin2.ID, &models.CreatePostRequest{Title: "Admin2 Post", Content: "Content"})

	result, err := svc.ListByAdmin(1, 10, admin1.ID, "")
	require.NoError(t, err)
	assert.Equal(t, int64(1), result.Total)
}

func TestPostService_ListByAdmin_FilterByStatus(t *testing.T) {
	db := setupTestDB(t)

	admin := &models.Admin{Username: "poster", DisplayName: "Poster"}
	_ = admin.SetPassword("pass")
	db.Create(admin)

	svc := NewPostService(db)

	svc.Create(admin.ID, &models.CreatePostRequest{Title: "Draft", Content: "Content"})
	svc.Create(admin.ID, &models.CreatePostRequest{Title: "Published", Content: "Content", Status: "published"})

	result, err := svc.ListByAdmin(1, 10, admin.ID, "draft")
	require.NoError(t, err)
	assert.Equal(t, int64(1), result.Total)
}

func TestPostService_ListByAdmin_InvalidParams(t *testing.T) {
	db := setupTestDB(t)
	svc := NewPostService(db)

	result, err := svc.ListByAdmin(-1, 0, 1, "")
	require.NoError(t, err)
	assert.Equal(t, 1, result.Page)
	assert.Equal(t, 10, result.PageSize)
}

func TestPostService_List_LargePageSize(t *testing.T) {
	db := setupTestDB(t)
	svc := NewPostService(db)

	result, err := svc.List(1, 100, "", "", "", "", "")
	require.NoError(t, err)
	assert.Equal(t, 10, result.PageSize) // Capped at 50 but set to 10 via default
}

func TestPostService_IncrementViewCount(t *testing.T) {
	db := setupTestDB(t)

	admin := &models.Admin{Username: "poster", DisplayName: "Poster"}
	_ = admin.SetPassword("pass")
	db.Create(admin)

	svc := NewPostService(db)

	req := &models.CreatePostRequest{Title: "Views", Content: "Content"}
	post, _ := svc.Create(admin.ID, req)

	assert.Equal(t, int64(0), post.ViewCount)

	err := svc.IncrementViewCount(post.ID)
	require.NoError(t, err)

	updated, _ := svc.GetByID(post.ID)
	assert.Equal(t, int64(1), updated.ViewCount)
}

func TestPostService_GetReferences(t *testing.T) {
	db := setupTestDB(t)

	admin := &models.Admin{Username: "poster", DisplayName: "Poster"}
	_ = admin.SetPassword("pass")
	db.Create(admin)

	svc := NewPostService(db)

	req := &models.CreatePostRequest{Title: "Refs", Content: "Content"}
	post, _ := svc.Create(admin.ID, req)

	db.Create(&models.Reference{PostID: post.ID, RefKey: "lamport1978", Title: "Time, Clocks, and the Ordering of Events", SortOrder: 1})
	db.Create(&models.Reference{PostID: post.ID, RefKey: "raft2014", Title: "In Search of an Understandable Consensus Algorithm", SortOrder: 0})

	refs, err := svc.GetReferences(post.ID)
	require.NoError(t, err)
	assert.Len(t, refs, 2)
	assert.Equal(t, "raft2014", refs[0].RefKey) // SortOrder 0 first
}

func TestPostService_GetVersions(t *testing.T) {
	db := setupTestDB(t)

	admin := &models.Admin{Username: "poster", DisplayName: "Poster"}
	_ = admin.SetPassword("pass")
	db.Create(admin)

	svc := NewPostService(db)

	req := &models.CreatePostRequest{Title: "Versioned", Content: "v1 content"}
	post, _ := svc.Create(admin.ID, req)

	db.Create(&models.PostVersion{PostID: post.ID, Version: 1, Content: "v1"})
	db.Create(&models.PostVersion{PostID: post.ID, Version: 2, Content: "v2"})

	versions, err := svc.GetVersions(post.ID)
	require.NoError(t, err)
	assert.Len(t, versions, 2)
	assert.Equal(t, 2, versions[0].Version) // DESC order
}

func TestPostService_CreateVersion(t *testing.T) {
	db := setupTestDB(t)

	admin := &models.Admin{Username: "poster", DisplayName: "Poster"}
	_ = admin.SetPassword("pass")
	db.Create(admin)

	svc := NewPostService(db)

	req := &models.CreatePostRequest{Title: "Versioned", Content: "Content"}
	post, _ := svc.Create(admin.ID, req)

	v1, err := svc.CreateVersion(post.ID, "Version 1 content", "Initial version")
	require.NoError(t, err)
	assert.Equal(t, 1, v1.Version)
	assert.NotNil(t, v1.ChangeLog)

	v2, err := svc.CreateVersion(post.ID, "Version 2 content", "")
	require.NoError(t, err)
	assert.Equal(t, 2, v2.Version)
	assert.Nil(t, v2.ChangeLog)
}

func TestEstimateReadingTime(t *testing.T) {
	tests := []struct {
		name    string
		content string
		minTime int
	}{
		{"empty", "", 1},
		{"short", "Hello world", 1},
		{"medium", func() string {
			s := ""
			for i := 0; i < 400; i++ {
				s += "word "
			}
			return s
		}(), 2},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			result := estimateReadingTime(tc.content)
			assert.GreaterOrEqual(t, result, tc.minTime)
		})
	}
}
