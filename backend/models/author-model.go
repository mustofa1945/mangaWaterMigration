package models

import (
	"time"
)

// 1. Definisikan tipe khusus untuk Enum
type Status string
type Gender string

const (
	StatusActive   Status = "active"
	StatusInactive Status = "inactive"

	GenderMale   Gender = "male"
	GenderFemale Gender = "female"
)

type Author struct {
	ID          uint64    `gorm:"primaryKey;autoIncrement"`
	Name        string    `gorm:"type:varchar(255);not null"`
	Gender      string    `gorm:"type:enum('male','female');not null"`
	DateOfBirth string    `gorm:"type:varchar(100);not null"`
	City        string    `gorm:"type:varchar(100);not null"`
	Country     string    `gorm:"type:varchar(100);not null"`
	Status      string    `gorm:"type:enum('active','inactive');default:'active'"`
	CreatedAt   time.Time `gorm:"default:current_timestamp"`
	UpdatedAt   time.Time `gorm:"default:current_timestamp"`

	Mangas []Manga `gorm:"foreignKey:AuthorID"`
}

func (Author) TableName() string {
	return "author" 
}