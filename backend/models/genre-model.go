package models

import (
	"time"
)

type Genre struct {
	ID   uint64 `gorm:"primaryKey;autoIncrement"`
	Name string `gorm:"type:varchar(100);unique;not null"`
	CreatedAt   time.Time `gorm:"default:current_timestamp"`
	UpdatedAt   time.Time `gorm:"default:current_timestamp"`
}
func (Genre) TableName() string {
	return "genre" // Best practice: gunakan nama jamak (plural) untuk tabel
}