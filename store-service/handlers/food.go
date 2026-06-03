package handlers

import (
	"net/http"
	"store-service/database"
	"store-service/models"

	"github.com/gin-gonic/gin"
)

type ReserveFoodRequest struct {
	OrderID string `json:"order_id"`
	FoodID  uint   `json:"food_id"`
}
type BookFoodRequest struct {
	OrderID string `json:"order_id"`
}

func ReserveFood(c *gin.Context) {
	var request ReserveFoodRequest
	err := c.ShouldBindJSON(&request)
	if err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	var model models.Packet
	result := database.DB.Where(
		"food_id = ? AND is_reserved = ? AND order_id IS NULL",
		request.FoodID,
		false,
	).First(&model)
	if result.Error != nil {

		c.JSON(http.StatusBadRequest, gin.H{
			"message": "food not available",
		})

		return
	}
	model.IsReserved = true
	model.OrderID = &request.OrderID
	database.DB.Save(&model)
	c.JSON(http.StatusOK, gin.H{
		"message": "food reserved",
	})

}

func BookFood(c *gin.Context) {

	var request BookFoodRequest
	err := c.ShouldBindJSON(&request)
	if err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	var model models.Packet
	result := database.DB.Where("order_id = ? AND is_reserved = ?", request.OrderID, true).First(&model)
	if result.Error != nil {

		c.JSON(http.StatusBadRequest, gin.H{
			"message": "food not available",
		})

		return
	}
	model.IsReserved = false
	database.DB.Save(&model)
	c.JSON(http.StatusOK, gin.H{
		"message": "food booked",
	})
}

func ReleaseFood(c *gin.Context) {
	var request BookFoodRequest
	err := c.ShouldBindJSON(&request)
	if err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	var model models.Packet
	result := database.DB.Where("order_id = ? AND is_reserved = ?", request.OrderID, true).First(&model)
	if result.Error != nil {

		c.JSON(http.StatusBadRequest, gin.H{
			"message": "food not available",
		})

		return
	}
	model.IsReserved = false
	model.OrderID = nil
	database.DB.Save(&model)
	c.JSON(http.StatusOK, gin.H{
		"message": "food  lock released",
	})

}
