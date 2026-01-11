package dto

import (
	"time"
)

type MainSliderHomeResponse struct {
	MangaID     uint64   `json:"manga_id"`
	MangaStatus string   `json:"manga_status"`
	MangaTitle  string   `json:"manga_title"`
	MangaDesc   string   `json:"manga_desc"`
	LargestCh   int      `json:"largest_ch"`
	LargestVol  int      `json:"largest_vol"`
	MangaImg    string   `json:"manga_img"`
	Genres      []string `json:"genres"` // Hasil dari GROUP_CONCAT
}

type TrendingMangaHomeResponse struct {
	TrendDay   []TrendingMangaInfo `json:"day"`
	TrendWeek  []TrendingMangaInfo `json:"week"`
	TrendMonth []TrendingMangaInfo `json:"month"`
}

type TrendingMangaInfo struct {
	MangaID           int64     `json:"manga_id"`
	MangaTitle        string    `json:"manga_title"`
	MangaViewed       int       `json:"manga_viewed"`
	MangaImage        string    `json:"manga_image"`
	LastChapterUpdate time.Time `json:"last_chapter_update"`
}

type MangaRecentlyUpdateResponse struct {
	MangaID        int64         `json:"manga_id"`
	MangaTitle     string        `json:"manga_title"`
	MangaType      string        `json:"manga_type"`
	MangaImage     string        `json:"manga_image"`
	LatestChapters []ChapterInfo `json:"latest_chapters"`
	LatestVolumes  []VolumeInfo  `json:"latest_volumes"`
}

type ChapterInfo struct {
	ID    string `json:"id"`
	Order string `json:"order"`
}

type VolumeInfo struct {
	ID    string `json:"id"`
	Order string `json:"order"`
}

type MangaReleaseResponse struct {
	MangaID    int64  `json:"manga_id"`
	MangaTitle string `json:"manga_title"`
	MangaImage string `json:"manga_image"`
}
