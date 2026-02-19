package models

import "time"

type Post struct {
	ID              uint64     `json:"id" gorm:"primaryKey;autoIncrement"`
	Title           string     `json:"title" gorm:"size:512;not null"`
	Slug            string     `json:"slug" gorm:"uniqueIndex;size:512;not null"`
	Subtitle        *string    `json:"subtitle" gorm:"size:512"`
	Excerpt         *string    `json:"excerpt" gorm:"type:text"`
	Content         string     `json:"content" gorm:"type:longtext;not null"`
	ContentHTML     *string    `json:"content_html" gorm:"type:longtext"`
	CoverImage      *string    `json:"cover_image" gorm:"type:text"`
	AdminID         uint64     `json:"admin_id" gorm:"not null;index"`
	Admin           Admin      `json:"admin" gorm:"foreignKey:AdminID"`
	CategoryID      *uint64    `json:"category_id" gorm:"index"`
	Category        *Category  `json:"category,omitempty" gorm:"foreignKey:CategoryID"`
	SeriesID        *uint64    `json:"series_id" gorm:"index"`
	Series          *Series    `json:"series,omitempty" gorm:"foreignKey:SeriesID"`
	SeriesOrder     *int       `json:"series_order"`
	Difficulty      string     `json:"difficulty" gorm:"type:varchar(20);default:intermediate"`
	ReadingTime     *int       `json:"reading_time"`
	Status          string     `json:"status" gorm:"type:varchar(20);default:draft;index"`
	Featured        bool       `json:"featured" gorm:"default:false;index"`
	ViewCount       int64      `json:"view_count" gorm:"default:0"`
	PublishedAt     *time.Time `json:"published_at"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
	MetaTitle       *string    `json:"meta_title" gorm:"size:512"`
	MetaDescription *string    `json:"meta_description" gorm:"type:text"`
	Tags            []Tag      `json:"tags" gorm:"many2many:post_tags;"`
}

func (Post) TableName() string {
	return "posts"
}

type CreatePostRequest struct {
	Title       string   `json:"title" binding:"required"`
	Subtitle    string   `json:"subtitle"`
	Excerpt     string   `json:"excerpt"`
	Content     string   `json:"content" binding:"required"`
	ContentHTML string   `json:"content_html"`
	CoverImage  string   `json:"cover_image"`
	CategoryID  *uint64  `json:"category_id"`
	SeriesID    *uint64  `json:"series_id"`
	SeriesOrder *int     `json:"series_order"`
	Difficulty  string   `json:"difficulty"`
	Status      string   `json:"status"`
	Featured    bool     `json:"featured"`
	TagIDs      []uint64 `json:"tag_ids"`
}

type UpdatePostRequest struct {
	Title           string   `json:"title"`
	Subtitle        string   `json:"subtitle"`
	Excerpt         string   `json:"excerpt"`
	Content         string   `json:"content"`
	ContentHTML     string   `json:"content_html"`
	CoverImage      string   `json:"cover_image"`
	CategoryID      *uint64  `json:"category_id"`
	SeriesID        *uint64  `json:"series_id"`
	SeriesOrder     *int     `json:"series_order"`
	Difficulty      string   `json:"difficulty"`
	Status          string   `json:"status"`
	Featured        *bool    `json:"featured"`
	TagIDs          []uint64 `json:"tag_ids"`
	MetaTitle       string   `json:"meta_title"`
	MetaDescription string   `json:"meta_description"`
}

type PostListResponse struct {
	Posts     []Post `json:"posts"`
	Total     int64  `json:"total"`
	Page      int    `json:"page"`
	PageSize  int    `json:"page_size"`
	TotalPage int    `json:"total_page"`
}
