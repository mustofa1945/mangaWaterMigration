package models


type ChapterPage struct {
	ID         uint64  `gorm:"primaryKey;autoIncrement"`
	PathUrl    string  `gorm:"type:varchar(255);not null"`
	OrderImage int     `gorm:"uniqueIndex:idx_ch_order"`
	ChID       uint64  `gorm:"uniqueIndex:idx_ch_order"`
	Chapter    Chapter `gorm:"foreignKey:ChID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE"`
}

func (ChapterPage) TableName() string {
	return "chapter_page" // Menggunakan plural
}