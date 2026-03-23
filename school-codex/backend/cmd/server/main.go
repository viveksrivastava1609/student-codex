package main

import (
	"log"

	"school-codex/backend/internal/config"
	"school-codex/backend/internal/handlers"
	"school-codex/backend/internal/repository"
	"school-codex/backend/internal/service"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func main() {
	appConfig := config.Load()

	studentRepository := repository.NewInMemoryStudentRepository()
	dashboardService := service.NewDashboardService(studentRepository)
	studentHandler := handlers.NewStudentHandler(studentRepository, dashboardService)

	router := gin.Default()
	router.Use(cors.New(cors.Config{
		AllowOrigins:     []string{appConfig.FrontendOrigin},
		AllowMethods:     []string{"GET", "POST", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type"},
		AllowCredentials: false,
	}))

	handlers.RegisterRoutes(router, studentHandler)

	log.Printf("starting %s on %s", appConfig.AppName, appConfig.ServerAddress())
	if err := router.Run(appConfig.ServerAddress()); err != nil {
		log.Fatalf("server failed: %v", err)
	}
}
