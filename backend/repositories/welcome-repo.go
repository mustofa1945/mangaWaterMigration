package repositories

import (
	"app-manga-milky/models"
	"gorm.io/gorm"
)

//Create interface for mempermudah
type WelcomeInterface interface {
	GetGenresApi() ([]models.Genre , error)
	GetTypeMangaApi() ([]models.TypeManga , error)
}

//Use db from locak struct don global
type WelcomeRepo struct {
	db *gorm.DB
}

func NewWelcomeRepo (db *gorm.DB) *WelcomeRepo {
	return &WelcomeRepo{db : db}
}

func (r *WelcomeRepo) GetGenresApi() ([]models.Genre , error) {
	var genres []models.Genre

	if err := r.db.Find(&genres).Error; err != nil {
		return nil , err
	}

	return genres , nil

}

func (r *WelcomeRepo) GetTypeMangaApi() ([]models.TypeManga , error) {
	var typesManga []models.TypeManga

	if err := r.db.Find(&typesManga).Error; err != nil {
		return nil , err
	}

	return typesManga , nil
}