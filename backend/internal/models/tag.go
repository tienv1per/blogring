package models

import "time"

type Tag struct {
	ID        uint64    `json:"id" gorm:"primaryKey;autoIncrement"`
	Name      string    `json:"name" gorm:"size:100;not null"`
	Slug      string    `json:"slug" gorm:"uniqueIndex;size:100;not null"`
	Color     *string   `json:"color" gorm:"size:7"`
	CreatedAt time.Time `json:"created_at"`
	Posts     []Post    `json:"-" gorm:"many2many:post_tags;"`
}

func (Tag) TableName() string {
	return "tags"
}

type CreateTagRequest struct {
	Name  string `json:"name" binding:"required"`
	Color string `json:"color"`
}
