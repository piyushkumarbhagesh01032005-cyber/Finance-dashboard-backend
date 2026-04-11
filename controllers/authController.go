package controllers

import (
	"finance-dashboard-backend/config"
	"finance-dashboard-backend/dto"
	"finance-dashboard-backend/models"
	"finance-dashboard-backend/utils"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

// @Summary Register user
// @Description Create new user
// @Tags Auth
// @Accept json
// @Produce json
// @Param user body dto.RegisterRequest true "User data"
// @Success 201 {object} dto.UserResponse
// @Router /register [post]
func Register(c *gin.Context) {
	var req dto.RegisterRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": "Invalid request"})
		return
	}

	hashed, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		c.JSON(500, gin.H{"error": "Server error"})
		return
	}

	user := models.User{
		Name:     req.Name,
		Email:    req.Email,
		Password: string(hashed),
	}

	config.DB.Create(&user)

	c.JSON(201, gin.H{"id": user.ID, "email": user.Email})
}

// @Summary Login user
// @Description Login with email and password
// @Tags Auth
// @Accept json
// @Produce json
// @Param user body dto.LoginRequest true "Login data"
// @Success 200 {object} dto.LoginResponse
// @Router /login [post]
func Login(c *gin.Context) {
	var req dto.LoginRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": "Invalid request"})
		return
	}

	var user models.User
	if err := config.DB.Where("email = ?", req.Email).First(&user).Error; err != nil {
		c.JSON(401, gin.H{"error": "Invalid credentials"})
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
		c.JSON(401, gin.H{"error": "Invalid credentials"})
		return
	}

	// 🔥 TOKEN GENERATE
	token, err := utils.GenerateToken(user.ID, user.Email, user.Role)
	if err != nil {
		c.JSON(500, gin.H{"error": "Could not generate token"})
		return
	}

	c.JSON(200, dto.LoginResponse{
		Message: "Login successful",
		Token:   token,
	})
}
