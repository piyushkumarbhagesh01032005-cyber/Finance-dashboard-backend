package services

import (
	"finance-dashboard-backend/models"
	"finance-dashboard-backend/repositories"
	"fmt"

	"finance-dashboard-backend/utils"
)

func RegisterUser(user models.User) models.User {

	hash, _ := utils.HashPassword(user.Password)

	user.Password = hash

	repositories.CreateUser(user)

	return user
}

func LoginUser(email string, password string) (string, error) {
	user := repositories.FindUserByEmail(email)

	if user.ID == 0 {
		return "", fmt.Errorf("user not found")
	}

	err := utils.CheckPassword(user.Password, password)
	if err != nil {
		return "", err
	}

	token, err := utils.GenerateToken(user.ID, user.Email, user.Role)
	if err != nil {
		return "", err
	}

	return token, nil
}
