package models

import (
	"time"
)

type Chapter struct {
	ID           uint64        `gorm:"primaryKey;autoIncrement"`
	MangaID      uint64        `gorm:"uniqueIndex:idx_manga_chapter_lang;uniqueIndex:idx_manga_order_lang"`
	LangID       uint64        `gorm:"uniqueIndex:idx_manga_chapter_lang;uniqueIndex:idx_manga_order_lang"`
	ChapterLabel string        `gorm:"type:varchar(50);not null;uniqueIndex:idx_manga_chapter_lang"`
	ChapterOrder int           `gorm:"not null;uniqueIndex:idx_manga_order_lang"`
	Manga        Manga         `gorm:"constraint:OnUpdate:CASCADE,OnDelete:CASCADE"`
	Lang         Lang          `gorm:"constraint:OnUpdate:CASCADE,OnDelete:CASCADE"`
	Pages        []ChapterPage `gorm:"foreignKey:ChID"`
	CreatedAt    time.Time
	UpdatedAt    time.Time
}
func (Chapter) TableName() string {
	return "chapter"
}