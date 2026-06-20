package models

import "gorm.io/gorm"

type OrderItem struct {
	gorm.Model

	OrderID   uint    `json:"order_id"`
	ProductID uint    `json:"product_id"`
	Qty       int     `json:"qty"`
	Price     float64 `json:"price"`

	Order   Order   `gorm:"foreignKey:OrderID"`
	Product Product `gorm:"foreignKey:ProductID"`
}