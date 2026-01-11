package services

import (
	"app-manga-milky/models"
	"app-manga-milky/repositories"
	"context"
	"errors"
	"fmt"
	"golang.org/x/sync/errgroup"
)

type WelcomeService struct {
	RepoWelcome *repositories.WelcomeRepo
}

func NewWelcomeService(repoWelcome *repositories.WelcomeRepo) *WelcomeService {
	return &WelcomeService{RepoWelcome: repoWelcome}
}

func (w *WelcomeService) GetWelcomeApi(ctx context.Context) ([]models.Genre, []models.TypeManga, error) {
	var dataGenres []models.Genre
	var dataTypesManga []models.TypeManga

	// Menggunakan errgroup untuk menjalankan task secara paralel
	g, _ := errgroup.WithContext(ctx)

	// Task 1: Ambil Genre
	g.Go(func() error {
		var err error
		dataGenres, err = w.RepoWelcome.GetGenresApi()
		if err != nil {
			return fmt.Errorf("failed to fetch genres: %w", err)
		}
		return nil
	})

	// Task 2: Ambil Type Manga
	g.Go(func() error {
		var err error
		dataTypesManga, err = w.RepoWelcome.GetTypeMangaApi()
		if err != nil {
			return fmt.Errorf("failed to fetch manga types: %w", err)
		}
		return nil
	})


	if err := g.Wait(); err != nil {
		return nil , nil , err
	}

	// Cek jika data kosong setelah keduanya berhasil
	if len(dataGenres) == 0 && len(dataTypesManga) == 0 {
		return nil, nil, errors.New("data is empty")
	
	}
	return dataGenres, dataTypesManga, nil
}


