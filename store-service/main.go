package main

import (
	"store-service/database"
	"store-service/handlers"
	"store-service/models"

	"github.com/gin-gonic/gin"
)

func main() {

	database.Connect()

	// dummy data
	for i := 0; i < 5; i++ {
		database.DB.Create(&models.Packet{
			FoodID: 1,
		})
	}

	r := gin.Default()

	r.POST("/store/food/reserve", handlers.ReserveFood)
	r.POST("/store/food/book", handlers.BookFood)
	r.POST("/store/food/release", handlers.ReleaseFood)
	r.Run(":8081")
}
