package controllers

import (
	"net/http"

	"ecommerce/config"
	"ecommerce/models"

	"github.com/gin-gonic/gin"
)

func AddToCart(c *gin.Context) {

	var cart models.Cart

	if err := c.ShouldBindJSON(&cart); err != nil {

		c.JSON(http.StatusBadRequest, gin.H{
			"message": err.Error(),
		})

		return
	}

	config.DB.Create(&cart)

	c.JSON(http.StatusCreated, cart)
}

func GetCart(c *gin.Context) {

	userID := c.GetUint("user_id")

	var carts []models.Cart

	config.DB.
		Preload("Product").
		Where("user_id = ?", userID).
		Find(&carts)

	c.JSON(http.StatusOK, carts)
}

func RemoveCart(c *gin.Context) {

	id := c.Param("id")

	config.DB.Delete(&models.Cart{}, id)

	c.JSON(http.StatusOK, gin.H{
		"message": "Item removed",
	})
}