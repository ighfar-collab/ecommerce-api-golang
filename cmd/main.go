package main

import (
	"log"
	"os"

	"ecommerce/config"
	"ecommerce/models"
	"ecommerce/routes"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {

	// Load .env
	err := godotenv.Load()
	if err != nil {
		log.Println(".env file not found")
	}

	// Database Connection
	config.ConnectDB()

	// Auto Migration
	config.DB.AutoMigrate(
		&models.User{},
		&models.Category{},
		&models.Product{},
		&models.Cart{},
		&models.Order{},
		&models.OrderItem{},
	)

	r := gin.Default()

	// Routes
	routes.SetupRoutes(r)

	port := os.Getenv("PORT")

	if port == "" {
		port = "8080"
	}

	log.Println("Server running on port :", port)

	r.Run(":" + port)
}