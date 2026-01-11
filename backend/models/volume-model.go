package models

import (
	"time"
)

type Volume struct {
	ID          uint64   `gorm:"primaryKey;autoIncrement"`
	MangaID     uint64   `gorm:"uniqueIndex:idx_manga_vol"`
	VolumeOrder int      `gorm:"default:1;not null;uniqueIndex:idx_manga_vol"`
	UrlImage    string   `gorm:"type:varchar(255)"`
	Manga       Manga    `gorm:"constraint:OnUpdate:CASCADE,OnDelete:CASCADE"`
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

func (Volume) TableName() string {
	return "volume" 
}