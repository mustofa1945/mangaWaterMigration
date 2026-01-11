package controllers

import (
	"app-manga-milky/services"
	"net/http"

	"github.com/gin-gonic/gin"
)

type WelcomeController struct {
	// Controller memanggil Service, bukan Repository langsung
	welcomeService *services.WelcomeService
}

func NewWelcomeController(s *services.WelcomeService) *WelcomeController {
	return &WelcomeController{
		welcomeService: s,
	}
}

func (ctrl *WelcomeController) GetWelcomeData(c *gin.Context) {
	// 1. Panggil Service
	// Kita teruskan Context dari Gin (berguna untuk timeout/tracing)
	genres, types, err := ctrl.welcomeService.GetWelcomeApi(c.Request.Context())

	// 2. Handling Error dari Service
	if err != nil {
		// Jika error karena data kosong, beri status 404
		if err.Error() == "data is empty" {
			c.JSON(http.StatusNotFound, gin.H{
				"status":  "error",
				"message": "Data tidak ditemukan",
			})
			return
		}

		// Jika error sistem/database, beri status 500
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  "error",
			"message": "Terjadi kesalahan pada server: " + err.Error(),
		})
		return
	}

	// 3. Response Berhasil (Best Practice: Gunakan wrapper yang konsisten)
	c.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"message": "Data berhasil dimuat",
		"data": gin.H{
			"genres":      genres,
			"manga_types": types,
		},
	})
}