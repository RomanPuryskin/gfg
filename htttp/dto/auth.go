package dto

import "github.com/booking_service/internal/domain/entity"

type DummyLoginRequest struct {
	Role string `json:"role"`
}

type Token struct {
	Token string `json:"token"`
}

type RegisterUserRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
	Role     string `json:"role"`
}

type LoginUserRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type RegisterUserResponse struct {
	User entity.User `json:"user"`
}
