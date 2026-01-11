package models

import (
	"time"
)	

type Bookmark struct {
	MangaID   uint64    `gorm:"primaryKey"`
	UserID    uint64    `gorm:"primaryKey"`
	CreatedAt time.Time `gorm:"default:current_timestamp"`
	User      User      `gorm:"constraint:OnUpdate:CASCADE,OnDelete:CASCADE"`
	Manga     Manga     `gorm:"constraint:OnUpdate:CASCADE,OnDelete:CASCADE"`
}

func (Bookmark) TableName() string {
	return "bookmark" // Standar plural (jamak)
}