package models

type Order struct {
	ID     string `gorm:"primaryKey"`
	FoodID uint
	Status string
}
