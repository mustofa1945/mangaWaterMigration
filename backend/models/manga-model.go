package models

import (
	"time"
)

type Manga struct {
	ID            uint64       `gorm:"primaryKey;autoIncrement"`
	Title         string       `gorm:"type:varchar(255);not null"`
	IdnTitle      string       `gorm:"type:varchar(150);not null"`
	StoryConcept  string       `gorm:"type:varchar(50);not null"`
	Description   string       `gorm:"type:text;not null"`
	ReleaseYear   int          `gorm:"type:year;not null"`
	UrlImage      string       `gorm:"type:varchar(100);not null"`
	Viewed        int          `gorm:"default:0"`
	AuthorID      *uint64      `gorm:"default:1"`
	Author        Author       `gorm:"foreignKey:AuthorID;constraint:OnUpdate:CASCADE,OnDelete:SET NULL"`
	TypeMangaID   uint64       `gorm:"default:1"`
	TypeManga     TypeManga    `gorm:"foreignKey:TypeMangaID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT"`
	StatusMangaID uint64       `gorm:"default:1"`
	StatusManga   StatusManga  `gorm:"foreignKey:StatusMangaID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT"`
	Genres        []Genre      `gorm:"many2many:pivot_manga_genres;"`
	Chapters      []Chapter    `gorm:"foreignKey:MangaID"`
	Volumes       []Volume     `gorm:"foreignKey:MangaID"`
	CreatedAt     time.Time    `gorm:"default:current_timestamp"`
	UpdatedAt     time.Time    `gorm:"default:current_timestamp"`
}
func (Manga) TableName() string {
	return "manga" // Menggunakan plural adalah standar database profesional
}