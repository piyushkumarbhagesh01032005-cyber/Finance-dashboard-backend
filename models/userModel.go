package models

import "gorm.io/gorm"

type User struct {
	gorm.Model

	Name     string `json:"name"`
	Email    string `json:"email" gorm:"unique; not nll"`
	Password string `json:"password" gorm:"not null"`
	Role     string `json:"role" gorm:"default:user"`
	Status   string `json:"status" gorm:"default:active"`
}
