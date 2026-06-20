package models

import "gorm.io/gorm"

type User struct {
	gorm.Model

	Name     string `json:"name" gorm:"not null"`
	Email    string `json:"email" gorm:"unique;not null"`
	Password string `json:"-"`
	Role     string `json:"role" gorm:"default:customer"`

	Carts  []Cart  `gorm:"foreignKey:UserID"`
	Orders []Order `gorm:"foreignKey:UserID"`
}