package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"order-service/database"
	"order-service/models"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func PlaceOrder(c *gin.Context) {

	orderID := uuid.New().String()
	var req struct {
		FoodID uint `json:"food_id"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": "invalid request body"})
		return
	}
	order := models.Order{
		ID:     orderID,
		FoodID: req.FoodID,
		Status: "Pending",
	}

	if err := database.DB.Create(&order).Error; err != nil {

		c.JSON(500, gin.H{"error": "failed to place order"})
		return
	}
	// call /store/food/reserve

	payload := map[string]interface{}{
		"order_id": orderID,
		"food_id":  req.FoodID,
	}
	jsonData, _ := json.Marshal(payload)
	resp, err := http.Post("http://localhost:8081/store/food/reserve", "application/json", bytes.NewBuffer(jsonData))
	if err != nil || resp.StatusCode != 200 {
		order.Status = "FAILED"
		database.DB.Save(&order)
		c.JSON(500, gin.H{"error": "failed to place order"})
		return
	}

	payload2 := map[string]interface{}{
		"order_id": orderID,
	}
	jsonData2, _ := json.Marshal(payload2)
	resp2, err := http.Post("http://localhost:8082/store/agent/reserve", "application/json", bytes.NewBuffer(jsonData2))
	if err != nil || resp2.StatusCode != 200 {
		order.Status = "FAILED"
		database.DB.Save(&order)
		resp, err := http.Post("http://localhost:8081/store/food/release", "application/json", bytes.NewBuffer(jsonData2))
		if err != nil || resp.StatusCode != 200 {
			c.JSON(500, gin.H{"error": "failed to place order"})
			return
		}
		c.JSON(500, gin.H{"error": "failed to place order"})
		return

	}

	resp3, err := http.Post("http://localhost:8081/store/food/book", "application/json", bytes.NewBuffer(jsonData2))
	if err != nil || resp3.StatusCode != 200 {
		order.Status = "FAILED"
		database.DB.Save(&order)
		c.JSON(500, gin.H{"error": "failed to place order"})
		return

	}

	resp4, err := http.Post("http://localhost:8082/store/agent/book", "application/json", bytes.NewBuffer(jsonData2))
	if err != nil || resp4.StatusCode != 200 {
		order.Status = "FAILED"
		database.DB.Save(&order)
		resp5, err := http.Post("http://localhost:8081/delivery/food/release", "application/json", bytes.NewBuffer(jsonData2))
		if err != nil || resp5.StatusCode != 200 {
			order.Status = "FAILED"
			database.DB.Save(&order)
			c.JSON(500, gin.H{"error": "failed to place order"})
			return

		}
		resp6, err := http.Post("http://localhost:8082/store/agent/release", "application/json", bytes.NewBuffer(jsonData2))
		if err != nil || resp6.StatusCode != 200 {
			order.Status = "FAILED"
			database.DB.Save(&order)
			c.JSON(500, gin.H{"error": "failed to place order"})
			return

		}
		c.JSON(500, gin.H{"error": "failed to place order"})
		return

	}
	order.Status = "Success"
	database.DB.Save(&order)
	c.JSON(200, gin.H{"message": "order placed successfully"})

}
