package dto

type RegisterRequest struct {
	Name     string `json:"name" example:"John Doe" binding:"required"`
	Email    string `json:"email" example:"john.doe@example.com" binding:"required,email"`
	Password string `json:"password" example:"securepassword" binding:"required"`
}

type LoginRequest struct {
	Email    string `json:"email" example:"john.doe@example.com" binding:"required,email"`
	Password string `json:"password" example:"securepassword" binding:"required"`
}

type UserResponse struct {
	ID     uint   `json:"id" example:"1"`
	Name   string `json:"name" example:"John Doe"`
	Email  string `json:"email" example:"john@example.com"`
	Role   string `json:"role" example:"user"`
	Status string `json:"status" example:"active"`
}

type LoginResponse struct {
	Message string `json:"message" example:"Login successful"`
	Token   string `json:"token" example:"eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9"`
}
