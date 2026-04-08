package services

import (
	"finance-dashboard-backend/models"
	"finance-dashboard-backend/repositories"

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

	err := utils.CheckPassword(user.Password, password)

	if err != nil {
		return "", err
	}

	token, _ := utils.GenerateToken(user.ID, user.Role)

	return token, nil
}
