package models

type Reference struct {
	ID          uint64  `json:"id" gorm:"primaryKey;autoIncrement"`
	PostID      uint64  `json:"post_id" gorm:"not null;index"`
	RefKey      string  `json:"ref_key" gorm:"size:100;not null"`
	Title       string  `json:"title" gorm:"type:text;not null"`
	Authors     *string `json:"authors" gorm:"type:text"`
	URL         *string `json:"url" gorm:"type:text"`
	Year        *int    `json:"year"`
	Description *string `json:"description" gorm:"type:text"`
	SortOrder   int     `json:"sort_order" gorm:"default:0"`
}

func (Reference) TableName() string {
	return "post_references"
}
