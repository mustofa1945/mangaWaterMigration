package models

import (
	"time"
)

type HistoryMangaReaded struct {
	// Menggunakan composite primary key untuk efisiensi penyimpanan
	UserID   uint64    `gorm:"primaryKey;autoIncrement:false" json:"user_id"`
	MangaID  uint64    `gorm:"primaryKey;autoIncrement:false;index:idx_manga_user" json:"manga_id"`
	CreateAt time.Time `gorm:"default:CURRENT_TIMESTAMP" json:"create_at"`
}

func (HistoryMangaReaded) TableName() string {
	return "history_manga_readed"
}