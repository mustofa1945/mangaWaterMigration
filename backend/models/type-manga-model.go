package models

import (
	"time"
)

type TypeManga struct {
	ID        uint64    `gorm:"primaryKey;autoIncrement" json:"id"`
	Name      string    `gorm:"type:varchar(50);uniqueIndex;not null" json:"name"`
	CreatedAt time.Time `gorm:"default:CURRENT_TIMESTAMP" json:"created_at"`
	UpdatedAt time.Time `gorm:"default:CURRENT_TIMESTAMP" json:"updated_at"`

	Mangas []Manga `gorm:"foreignKey:TypeMangaID"`
}

func (TypeManga) TableName() string {
	return "type_manga"
}