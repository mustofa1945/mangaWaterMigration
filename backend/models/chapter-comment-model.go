package models

import (
	"time"
)

type ChapterComment struct {
	ID        uint64    `gorm:"primaryKey;autoIncrement" json:"id"`
	UserID    uint64    `gorm:"uniqueIndex:idx_user_ch;not null" json:"user_id"`
	ChID      uint64    `gorm:"uniqueIndex:idx_user_ch;index:idx_ch_user;not null" json:"ch_id"`
	Content   string    `gorm:"type:text;not null" json:"content"`
	CreatedAt time.Time `gorm:"default:CURRENT_TIMESTAMP" json:"created_at"`
	UpdatedAt time.Time `gorm:"default:CURRENT_TIMESTAMP" json:"updated_at"`
}

func (ChapterComment) TableName() string {
	return "chapter_comment"
}