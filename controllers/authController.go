package controllers

import (
	"finance-dashboard-backend/config"
	"finance-dashboard-backend/models"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

// @Summary Register user
// @Description Create new user
// @Tags Auth
// @Accept json
// @Produce json
// @Param user body models.User true "User data"
// @Success 201 {object} models.User
// @Router /register [post]
func Register(c *gin.Context) {
	var user models.User
	if err := c.ShouldBindJSON(&user); err != nil {
		c.JSON(400, gin.H{"error": "Invalid request"})
		return
	}
	hashed, err := bcrypt.GenerateFromPassword([]byte(user.Password), bcrypt.DefaultCost)
	if err != nil {
		c.JSON(500, gin.H{"error": "Server error"})
		return
	}
	user.Password = string(hashed)
	config.DB.Create(&user)
	c.JSON(201, gin.H{"id": user.ID, "email": user.Email})
}

// @Summary Login user
// @Description Login with email and password
// @Tags Auth
// @Accept json
// @Produce json
// @Param user body map[string]string true "Login data"
// @Success 200 {object} map[string]string
// @Router /login [post]
func Login(c *gin.Context) {
	var req map[string]string
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": "Invalid request"})
		return
	}
	var user models.User
	if err := config.DB.Where("email = ?", req["email"]).First(&user).Error; err != nil {
		c.JSON(401, gin.H{"error": "Invalid credentials"})
		return
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req["password"])); err != nil {
		c.JSON(401, gin.H{"error": "Invalid credentials"})
		return
	}
	c.JSON(200, gin.H{"message": "Login successful"})
}
