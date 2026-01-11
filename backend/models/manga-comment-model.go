package models

import (
	"time"
)

type MangaComment struct {
	ID        uint64    `gorm:"primaryKey;autoIncrement" json:"id"`
	Content   string    `gorm:"type:text;not null" json:"content"`
	UserID    uint64    `gorm:"index;not null" json:"user_id"`
	MangaID   uint64    `gorm:"index;not null" json:"manga_id"`
	CreatedAt time.Time `gorm:"default:CURRENT_TIMESTAMP" json:"created_at"`
	UpdatedAt time.Time `gorm:"default:CURRENT_TIMESTAMP" json:"updated_at"`

	// Relasi untuk Preload (Eager Loading)
	User  User  `gorm:"foreignKey:UserID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"user,omitempty"`
	Manga Manga `gorm:"foreignKey:MangaID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"manga,omitempty"`
}

func (MangaComment) TableName() string {
	return "manga_comment" // Menggunakan plural
}