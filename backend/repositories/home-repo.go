package repositories

import (
	"app-manga-milky/dto/response"
	"app-manga-milky/internal"
	"app-manga-milky/repositories/query"
	"context"
	"log"
	"fmt"

	"gorm.io/gorm"
)

type HomeRepository interface {
	GetMainSliderApi(ctx context.Context) ([]internal.MainSliderHomeInternal , error)
	GetTrendingManga(ctx context.Context, days int) ([]internal.TrendingMangaHomeInternal, error)
	GetLatestManga(ctx context.Context) ([]internal.MangaRentlyUpdateInternal, error)
	GetMangaRelease(ctx context.Context) ([]dto.MangaReleaseResponse, error)
}

type RepoHome struct {
	db *gorm.DB
}

const DAY string = "`1"
const WEEK string = "7"
const MONTH string = "30"

func NewRepoHome(db *gorm.DB) *RepoHome {
	return &RepoHome{db: db}
}

func (r *RepoHome) GetMainSliderApi(ctx context.Context) ([]internal.MainSliderHomeInternal, error) {
	var result []internal.MainSliderHomeInternal

	//
	query := query.SliderMainQuery
	// Eksekusi query
	err := r.db.WithContext(ctx).Raw(query).Scan(&result).Error

	if err != nil {
		log.Printf("Error executing GetMainSliderApi: %v", err)
		return nil, err
	}

	return result, nil
}

func (r *RepoHome) GetTrendingManga(ctx context.Context, days int) ([]internal.TrendingMangaHomeInternal, error) {
	var result []internal.TrendingMangaHomeInternal

	// Menggunakan fmt.Sprintf untuk menyuntikkan interval hari secara dinamis
	rawQuery := fmt.Sprintf(`
        WITH LatestChapters AS (
            SELECT manga_id, MAX(created_at) as max_created_at
            FROM Chapter
            WHERE created_at >= NOW() - INTERVAL %d DAY
            GROUP BY manga_id
        )
        SELECT
            m.id as manga_id,
            m.title as manga_title,
            m.viewed as manga_viewed,
            m.url_image as manga_image,
            lc.max_created_at as last_chapter_update
        FROM Manga m
        JOIN LatestChapters lc ON m.id = lc.manga_id
        ORDER BY m.viewed DESC, lc.max_created_at DESC
        LIMIT 7;`, days)

	err := r.db.WithContext(ctx).Raw(rawQuery).Scan(&result).Error
	return result, err
}


func (r *RepoHome) GetLatestManga(ctx context.Context) ([]internal.MangaRentlyUpdateInternal, error) {
	var result []internal.MangaRentlyUpdateInternal

	query := query.MangaRenctlyUpdateQuery

	err := r.db.WithContext(ctx).Raw(query).Scan(&result).Error

	if err != nil {
		return nil, err
	}

	return result, nil
}

func (r *RepoHome) GetMangaRelease(ctx context.Context) ([]dto.MangaReleaseResponse, error) {
	var result []dto.MangaReleaseResponse

	query := query.MangaReleaseQuery

	err := r.db.WithContext(ctx).Raw(query).Scan(&result).Error

	if err != nil {
		return nil, err
	}

	return result, nil
}
