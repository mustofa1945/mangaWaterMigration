package models

type Rating struct {
	Grade   int8   `gorm:"type:tinyint"`
	MangaID uint64 `gorm:"primaryKey"`
	UserID  uint64 `gorm:"primaryKey"`
	User    User   `gorm:"constraint:OnUpdate:CASCADE,OnDelete:CASCADE"`
	Manga   Manga  `gorm:"constraint:OnUpdate:CASCADE,OnDelete:CASCADE"`
}
func (Rating) TableName() string {
	return "rating" // Menggunakan jamak (plural)
}