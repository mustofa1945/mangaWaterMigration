package services

import (
	"context"
	"errors"
	"strings"

	resDto "app-manga-milky/dto/response"
	"app-manga-milky/internal"
	"app-manga-milky/repositories"

	"golang.org/x/sync/errgroup"
)

type HomeService struct {
	RepoHome repositories.HomeRepository // Gunakan Interface dari repo
}

func NewHomeService(repoHome repositories.HomeRepository) *HomeService {
	return &HomeService{RepoHome: repoHome}
}

func (r *HomeService) GetHomeServiceApi(ctx context.Context) (
	[]resDto.MainSliderHomeResponse,
	[]resDto.TrendingMangaHomeResponse,
	[]resDto.MangaRecentlyUpdateResponse,
	[]resDto.MangaReleaseResponse,
	error,
) {
	var (
		dataMainSlider          []resDto.MainSliderHomeResponse
		dataMangaTren            []resDto.TrendingMangaHomeResponse
		dataMangaRecentlyUpdate []resDto.MangaRecentlyUpdateResponse
		dataMangaRelease        []resDto.MangaReleaseResponse
	)

	g, ctx := errgroup.WithContext(ctx)

	// --- 1. Task: Main Slider ---
	g.Go(func() error {
		rows, err := r.RepoHome.GetMainSliderApi(ctx)
		if err != nil {
			return err
		}
		dataMainSlider = r.mapMainSlider(rows)
		return nil
	})

	// --- 2. Task: Trending Manga (Optimized Parallel) ---
	g.Go(func() error {
		trending := resDto.TrendingMangaHomeResponse{
			TrendDay:   []resDto.TrendingMangaInfo{},
			TrendWeek:  []resDto.TrendingMangaInfo{},
			TrendMonth: []resDto.TrendingMangaInfo{},
		}

		// Kita bisa pakai errgroup internal untuk paralelisme Day/Week/Month
		subG, subCtx := errgroup.WithContext(ctx)

		subG.Go(func() error {
			res, err := r.RepoHome.GetTrendingManga(subCtx, 1)
			trending.TrendDay = r.mapTrending(res)
			return err
		})
		subG.Go(func() error {
			res, err := r.RepoHome.GetTrendingManga(subCtx, 7)
			trending.TrendWeek = r.mapTrending(res)
			return err
		})
		subG.Go(func() error {
			res, err := r.RepoHome.GetTrendingManga(subCtx, 30)
			trending.TrendMonth = r.mapTrending(res)
			return err
		})

		if err := subG.Wait(); err != nil {
			return err
		}
		dataMangaTren = append(dataMangaTren, trending)
		return nil
	})

	// --- 3. Task: Recently Updated ---
	g.Go(func() error {
		rows, err := r.RepoHome.GetLatestManga(ctx)
		if err != nil {
			return err
		}
		dataMangaRecentlyUpdate = r.mapRecentlyUpdated(rows)
		return nil
	})

	// --- 4. Task: Manga Release ---
	g.Go(func() error {
		res, err := r.RepoHome.GetMangaRelease(ctx)
		dataMangaRelease = res
		return err
	})

	// Wait all tasks
	if err := g.Wait(); err != nil {
		return nil, nil, nil, nil, err
	}

	// Validasi jika semua data kosong
	if len(dataMainSlider) == 0 && len(dataMangaTren) == 0 && 
       len(dataMangaRecentlyUpdate) == 0 && len(dataMangaRelease) == 0 {
		return nil, nil, nil, nil, errors.New("data is empty")
	}

	return dataMainSlider, dataMangaTren, dataMangaRecentlyUpdate, dataMangaRelease, nil
}

// --- Private Mapping Helpers (Clean Code) ---

func (r *HomeService) mapMainSlider(rows []internal.MainSliderHomeInternal) []resDto.MainSliderHomeResponse {
	res := make([]resDto.MainSliderHomeResponse, 0, len(rows))
	for _, row := range rows {
		m := resDto.MainSliderHomeResponse{
			MangaID:     row.MangaID,
			MangaStatus: row.MangaStatus,
			MangaTitle:  row.MangaTitle,
			MangaDesc:   row.MangaDesc,
			LargestCh:   row.LargestCh,
			LargestVol:  row.LargestVol,
			MangaImg:    row.MangaImg,
			Genres:      strings.Split(row.Genres, ","),
		}
		res = append(res, m)
	}
	return res
}

func (r *HomeService) mapTrending(rows []internal.TrendingMangaHomeInternal) []resDto.TrendingMangaInfo {
	res := make([]resDto.TrendingMangaInfo, 0, len(rows))
	for _, row := range rows {
		res = append(res, resDto.TrendingMangaInfo{
			MangaID:           row.MangaID,
			MangaTitle:        row.MangaTitle,
			MangaViewed:       row.MangaViewed,
			MangaImage:        row.MangaImage,
			LastChapterUpdate: row.LastChapterUpdate,
		})
	}
	return res
}

func (r *HomeService) mapRecentlyUpdated(rows []internal.MangaRentlyUpdateInternal) []resDto.MangaRecentlyUpdateResponse {
	res := make([]resDto.MangaRecentlyUpdateResponse, 0, len(rows))
	for _, row := range rows {
		m := resDto.MangaRecentlyUpdateResponse{
			MangaID:    row.MangaID,
			MangaTitle: row.MangaTitle,
			MangaType:  row.MangaType,
			MangaImage: row.MangaImage,
		}

		// Helper untuk split dan grouping
		chIDs := strings.Split(row.ChID, ",")
		chOrders := strings.Split(row.LatestCh, ",")
		for i := 0; i < len(chIDs) && i < len(chOrders); i++ {
			if chIDs[i] != "" {
				m.LatestChapters = append(m.LatestChapters, resDto.ChapterInfo{
					ID:    chIDs[i],
					Order: chOrders[i],
				})
			}
		}

		volIDs := strings.Split(row.VolID, ",")
		volOrders := strings.Split(row.LatestVol, ",")
		for i := 0; i < len(volIDs) && i < len(volOrders); i++ {
			if volIDs[i] != "" {
				m.LatestVolumes = append(m.LatestVolumes, resDto.VolumeInfo{
					ID:    volIDs[i],    // Fixed: sebelumnya chIDs
					Order: volOrders[i], // Fixed: sebelumnya chOrders
				})
			}
		}
		res = append(res, m)
	}
	return res
}