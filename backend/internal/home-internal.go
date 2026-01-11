package internal

import "time"

type MainSliderHomeInternal struct {
	MangaID     uint64 `gorm:"column:manga_id"`
	MangaStatus string `gorm:"column:manga_status"`
	MangaTitle  string `gorm:"column:manga_title"`
	MangaDesc   string `gorm:"column:manga_desc"`
	LargestCh   int    `gorm:"column:largest_ch"`
	LargestVol  int    `gorm:"column:largest_vol"`
	MangaImg    string `gorm:"column:manga_img"`
	Genres      string `gorm:"column:genres"` // Hasil dari GROUP_CONCAT
}

type TrendingMangaHomeInternal struct {
	MangaID           int64     `gorm:"column:manga_id"`
	MangaTitle        string    `gorm:"column:manga_title"`
	MangaViewed       int       `gorm:"column:manga_viewed"`
	MangaImage        string    `gorm:"column:manga_image"`
	LastChapterUpdate time.Time `gorm:"column:last_chapter_update"`
}


type MangaRentlyUpdateInternal struct {
	MangaID    int64  `gorm:"column:manga_id"`
	MangaTitle string `gorm:"column:manga_title"`
	MangaType  string `gorm:"column:manga_type"`
	MangaImage string `gorm:"column:manga_image"`
	ChID       string `gorm:"column:ch_id"`      // string dari GROUP_CONCAT
	VolID      string `gorm:"column:vol_id"`     // string dari GROUP_CONCAT
	LatestCh   string `gorm:"column:latest_ch"`  // string dari GROUP_CONCAT
	LatestVol  string `gorm:"column:latest_vol"` // string dari GROUP_CONCAT
}
