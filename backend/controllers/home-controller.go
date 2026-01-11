package controllers

import (
	"app-manga-milky/services"
	"net/http"

	"github.com/gin-gonic/gin"
)

type HomeController struct {
	// Gunakan interface jika service Anda sudah memiliki interface
	homeService *services.HomeService
}

func NewHomeController(homeService *services.HomeService) *HomeController {
	return &HomeController{homeService: homeService}
}

func (h *HomeController) GetHomeAllApi(c *gin.Context) {
	// 1. Memanggil service dengan context dari Gin
	// Gunakan c.Request.Context() agar jika user membatalkan request, query DB juga berhenti
	slider, trending, recent, release, err := h.homeService.GetHomeServiceApi(c.Request.Context())

	// 2. Error Handling yang lebih rapi
	if err != nil {
		h.handleError(c, err)
		return
	}

	// 3. Response Sukses
	c.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"message": "data berhasil dimuat",
		"data": gin.H{
			"data_slider":        slider,
			"data_mangaTren":     trending,
			"data_mangaRecen":    recent,
			"data_MangaRelease":  release,
		},
	})
}

// 4. Pisahkan logika error ke fungsi privat agar GetHomeAllApi tetap bersih
func (h *HomeController) handleError(c *gin.Context, err error) {
	// Sebaiknya gunakan errors.Is(err, services.ErrDataEmpty) 
	// daripada membandingkan string mentah
	if err.Error() == "data is empty" {
		c.JSON(http.StatusNotFound, gin.H{
			"status":  "error",
			"message": "data tidak ditemukan",
		})
		return
	}

	c.JSON(http.StatusInternalServerError, gin.H{
		"status":  "error",
		"message": "terjadi kesalahan pada server",
		"debug":   err.Error(), // Opsional: sembunyikan di produksi
	})
}