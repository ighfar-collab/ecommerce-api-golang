package routes

import (
	"ecommerce/controllers"
	"ecommerce/middleware"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(r *gin.Engine) {

	api := r.Group("/api")

	// Public Routes
	api.POST("/register", controllers.Register)
	api.POST("/login", controllers.Login)

	// Protected Routes (User Login)
	auth := api.Group("/")
	auth.Use(middleware.AuthMiddleware())

	auth.GET("/cart", controllers.GetCart)
	auth.POST("/cart", controllers.AddToCart)
	auth.DELETE("/cart/:id", controllers.RemoveCart)

	auth.POST("/orders", controllers.Checkout)

	// Admin Routes
	admin := auth.Group("/")
	admin.Use(middleware.AdminOnly())

	admin.POST("/categories", controllers.CreateCategory)
	
	admin.POST("/products", controllers.CreateProduct)
	admin.PUT("/products/:id", controllers.UpdateProduct)
	admin.DELETE("/products/:id", controllers.DeleteProduct)

	// Public Product Routes
	api.GET("/products", controllers.GetProducts)
	api.GET("/products/:id", controllers.GetProduct)

	api.GET("/categories", controllers.GetCategories)
}