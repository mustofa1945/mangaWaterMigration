package models

import (
	"time"
)

type Role struct {
	ID        uint64    `gorm:"primaryKey;autoIncrement"`
	Name      string    `gorm:"type:varchar(100);unique;not null"`
	CreatedAt time.Time `gorm:"default:current_timestamp"`
	UpdatedAt time.Time `gorm:"default:current_timestamp"`
	Users     []User    `gorm:"foreignKey:RoleID"`
}

func (Role) TableName() string {
	return "role" // Menggunakan jamak (plural)
}