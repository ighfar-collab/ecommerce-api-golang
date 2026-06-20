package models

import "gorm.io/gorm"

type Product struct {
	gorm.Model

	CategoryID uint    `json:"category_id"`
	Name       string  `json:"name"`
	Description string `json:"description"`
	Price      float64 `json:"price"`
	Stock      int     `json:"stock"`
	Image      string  `json:"image"`

	Category Category `gorm:"foreignKey:CategoryID"`
}