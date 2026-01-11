package models

import (
	"time"
)

type Like struct {
	MangaID   uint64    `gorm:"primaryKey;autoIncrement:false" json:"manga_id"`
	UserID    uint64    `gorm:"primaryKey;autoIncrement:false" json:"user_id"`
	CreatedAt time.Time `gorm:"default:CURRENT_TIMESTAMP" json:"created_at"`
	
	User      User      `gorm:"foreignKey:UserID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`
	Manga     Manga     `gorm:"foreignKey:MangaID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`
}

func (Like) TableName() string {
	return "likes"
}
