package repositories

import (
	"finance-dashboard-backend/config"
	"finance-dashboard-backend/models"
)

func CreateUser(user models.User) {
	config.DB.Create(&user)
}

func FindUserByEmail(email string) models.User {
	var user models.User

	config.DB.Where("email= ?", email).First(&user)
	return user
}
