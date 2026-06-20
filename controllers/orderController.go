package controllers

import (
	"net/http"

	"ecommerce/config"
	"ecommerce/models"

	"github.com/gin-gonic/gin"
)

func Checkout(c *gin.Context) {

	userID := c.GetUint("user_id")

	var carts []models.Cart

	config.DB.
		Preload("Product").
		Where("user_id = ?", userID).
		Find(&carts)

	if len(carts) == 0 {

		c.JSON(http.StatusBadRequest, gin.H{
			"message": "Cart empty",
		})

		return
	}

	var total float64

	for _, item := range carts {
		total += float64(item.Qty) * item.Product.Price
	}

	order := models.Order{
		UserID: userID,
		Total:  total,
		Status: "pending",
	}

	config.DB.Create(&order)

	for _, item := range carts {

		orderItem := models.OrderItem{
			OrderID:   order.ID,
			ProductID: item.ProductID,
			Qty:       item.Qty,
			Price:     item.Product.Price,
		}

		config.DB.Create(&orderItem)

		config.DB.Model(&models.Product{}).
			Where("id = ?", item.ProductID).
			Update("stock",
				item.Product.Stock-item.Qty)
	}

	config.DB.
		Where("user_id = ?", userID).
		Delete(&models.Cart{})

	c.JSON(http.StatusCreated, gin.H{
		"message": "Checkout Success",
		"order":   order,
	})
}