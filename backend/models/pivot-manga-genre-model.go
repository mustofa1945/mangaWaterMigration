package models

type PivotMangaGenre struct {
	GenreID uint64 `gorm:"primaryKey;not null" json:"genre_id"`
	MangaID uint64 `gorm:"primaryKey;not null;index:idx_manga_genre" json:"manga_id"`
	
	// Relasi untuk memudahkan JOIN
	Genre   Genre  `gorm:"foreignKey:GenreID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`
	Manga   Manga  `gorm:"foreignKey:MangaID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`
}
func (PivotMangaGenre) TableName() string {
	return "pivot_manga_genre" 
}