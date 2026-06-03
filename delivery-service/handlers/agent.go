package handlers

import (
	"delivery-service/database"
	"delivery-service/models"
	"net/http"

	"github.com/gin-gonic/gin"
)

type ReserveAgentRequest struct {
	OrderID string `json:"order_id"`
}
type BookAgentRequest struct {
	OrderID string `json:"order_id"`
}

func ReserveAgent(c *gin.Context) {
	var request ReserveAgentRequest
	err := c.ShouldBindJSON(&request)
	if err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	var model models.Agent
	result := database.DB.Where(
		"is_reserved = ? AND order_id IS NULL",

		false,
	).First(&model)
	if result.Error != nil {

		c.JSON(http.StatusBadRequest, gin.H{
			"message": "agent not available",
		})

		return
	}
	model.IsReserved = true
	model.OrderID = &request.OrderID
	database.DB.Save(&model)
	c.JSON(http.StatusOK, gin.H{
		"message": "agent reserved",
	})

}

func BookAgent(c *gin.Context) {

	var request BookAgentRequest
	err := c.ShouldBindJSON(&request)
	if err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	var model models.Agent
	result := database.DB.Where("order_id = ? AND is_reserved = ?", request.OrderID, true).First(&model)
	if result.Error != nil {

		c.JSON(http.StatusBadRequest, gin.H{
			"message": "agent not available",
		})

		return
	}
	model.IsReserved = false
	database.DB.Save(&model)
	c.JSON(http.StatusOK, gin.H{
		"message": "agent booked",
	})
}

func ReleaseAgent(c *gin.Context) {
	var request BookAgentRequest
	err := c.ShouldBindJSON(&request)
	if err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	var model models.Agent
	result := database.DB.Where("order_id = ? AND is_reserved = ?", request.OrderID, true).First(&model)
	if result.Error != nil {

		c.JSON(http.StatusBadRequest, gin.H{
			"message": "agent not available",
		})

		return
	}
	model.IsReserved = false
	model.OrderID = nil
	database.DB.Save(&model)
	c.JSON(http.StatusOK, gin.H{
		"message": "agent  lock released",
	})

}
