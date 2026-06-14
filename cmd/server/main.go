package main

import (
	"fmt"
	"fraud-detection-api/internal/controllers"
	"fraud-detection-api/internal/database"
	"fraud-detection-api/internal/repository"
	"fraud-detection-api/internal/routes"
	"fraud-detection-api/internal/services"

	"github.com/gin-gonic/gin"
)
func main() {

    conn, err := database.ConnectDB()
    if err != nil {
        panic(err)
    }
    defer conn.Close()

	fmt.Println("Connected to Database!")

    engine := gin.Default()

    // Repository
    reviewRepo := &repository.ReviewRepo{
        DB: conn,
    }

    // Service
    reviewService := services.NewReviewService(reviewRepo)

    // Controller
    reviewController := controllers.NewReviewController(reviewService)

    // Router
    router := routes.NewRouter(reviewController)

    router.Init(engine)

    router.ReviewRoutes()

    engine.Run(":8080")
}