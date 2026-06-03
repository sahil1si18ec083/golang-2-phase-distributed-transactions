package models

type Packet struct {
	ID         uint `gorm:"primaryKey"`
	FoodID     uint
	IsReserved bool
	OrderID    *string
}
