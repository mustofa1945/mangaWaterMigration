package models

import (
	"time"
)

type StatusManga struct {
	ID        uint64    `gorm:"primaryKey;autoIncrement" json:"id"`
	Name      string    `gorm:"type:varchar(30);unique;not null;index" json:"name"`
	CreatedAt time.Time `gorm:"default:CURRENT_TIMESTAMP" json:"created_at"`
	UpdatedAt time.Time `gorm:"default:CURRENT_TIMESTAMP" json:"updated_at"`

	Mangas []Manga `gorm:"foreignKey:StatusMangaID" json:"-"`
}

func (StatusManga) TableName() string {
	return "status_manga" // Menggunakan plural untuk standar database profesional
}