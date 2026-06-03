package main

import (
	"order-service/handlers"

	"github.com/gin-gonic/gin"
)

func main() {

	r := gin.Default()

	r.POST("/order/place", handlers.PlaceOrder)

	r.Run(":8080")
}
