package controllers

import (
	"ecommerce/config"
	"ecommerce/models"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

func Login(c *gin.Context) {

	var request struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	c.ShouldBindJSON(&request)

	var user models.User

	if err := config.DB.
		Where("email = ?", request.Email).
		First(&user).Error; err != nil {

		c.JSON(401, gin.H{
			"message": "User not found",
		})

		return
	}

	err := bcrypt.CompareHashAndPassword(
		[]byte(user.Password),
		[]byte(request.Password),
	)

	if err != nil {

		c.JSON(401, gin.H{
			"message": "Wrong password",
		})

		return
	}

	token := jwt.NewWithClaims(
		jwt.SigningMethodHS256,
		jwt.MapClaims{
			"id":    user.ID,
			"role":  user.Role,
			"email": user.Email,
		},
	)

	tokenString, _ := token.SignedString(
		[]byte(os.Getenv("JWT_SECRET")),
	)

	c.JSON(200, gin.H{
		"token": tokenString,
	})
}
