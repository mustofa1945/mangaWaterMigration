package main

import (
	"app-manga-milky/config"
	"app-manga-milky/controllers"
	"app-manga-milky/repositories"
	"app-manga-milky/services" // Pastikan import service
	"github.com/gin-gonic/gin"
)

func main() {
    config.LoadEnv()
    config.ConnectDatabase()

    db := config.DB

    // Init Layers
    welcomeRepo := repositories.NewWelcomeRepo(db)
    repoHome := repositories.NewRepoHome(db)
    welcomeService := services.NewWelcomeService(welcomeRepo)
    homeService := services.NewHomeService(repoHome)
    welcomeController := controllers.NewWelcomeController(welcomeService)
    homeController := controllers.NewHomeController(homeService)


    r := gin.Default()

    // Menggunakan method dari controller
    r.GET("/", welcomeController.GetWelcomeData)
    
    r.GET("/home" , homeController.GetHomeAllApi)

    r.Run(":8080")
}