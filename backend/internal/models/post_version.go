package models

import "time"

type PostVersion struct {
	ID        uint64    `json:"id" gorm:"primaryKey;autoIncrement"`
	PostID    uint64    `json:"post_id" gorm:"not null;index"`
	Version   int       `json:"version" gorm:"not null"`
	Content   string    `json:"content" gorm:"type:longtext;not null"`
	ChangeLog *string   `json:"change_log" gorm:"type:text"`
	CreatedAt time.Time `json:"created_at"`
}

func (PostVersion) TableName() string {
	return "post_versions"
}
