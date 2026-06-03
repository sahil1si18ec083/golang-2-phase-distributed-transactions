package models

type Agent struct {
	ID         uint `gorm:"primaryKey"`
	IsReserved bool
	OrderID    *string
}
