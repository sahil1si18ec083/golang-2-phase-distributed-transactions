package main

import (
	"delivery-service/database"
	"delivery-service/handlers"
	"delivery-service/models"

	"github.com/gin-gonic/gin"
)

func main() {

	database.Connect()

	// dummy data
	for i := 1; i <= 5; i++ {
		database.DB.Create(&models.Agent{
			ID: uint(i),
		})
	}

	r := gin.Default()

	r.POST("/delivery/agent/reserve", handlers.ReserveAgent)
	r.POST("/delivery/agent/book", handlers.BookAgent)
	r.POST("/delivery/agent/release", handlers.ReleaseAgent)
	r.Run(":8082")
}
