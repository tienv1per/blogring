package models

import "time"

type Series struct {
	ID          uint64    `json:"id" gorm:"primaryKey;autoIncrement"`
	Title       string    `json:"title" gorm:"size:512;not null"`
	Slug        string    `json:"slug" gorm:"uniqueIndex;size:512;not null"`
	Description *string   `json:"description" gorm:"type:text"`
	CoverImage  *string   `json:"cover_image" gorm:"type:text"`
	Status      string    `json:"status" gorm:"type:varchar(20);default:ongoing"`
	AdminID     *uint64   `json:"admin_id" gorm:"index"`
	Admin       *Admin    `json:"admin,omitempty" gorm:"foreignKey:AdminID"`
	Posts       []Post    `json:"posts,omitempty" gorm:"foreignKey:SeriesID"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (Series) TableName() string {
	return "series"
}

type CreateSeriesRequest struct {
	Title       string `json:"title" binding:"required"`
	Description string `json:"description"`
	CoverImage  string `json:"cover_image"`
	Status      string `json:"status"`
}

type UpdateSeriesRequest struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	CoverImage  string `json:"cover_image"`
	Status      string `json:"status"`
}
