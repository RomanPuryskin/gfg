package entity

import (
	"net/mail"
	"time"

	"github.com/google/uuid"
)

type Role string

const (
	RoleAdmin Role = "admin"
	RoleUser  Role = "user"
)

const (
	DummyAdminID = "00000000-0000-0000-0000-000000000000"
	DummyUserID  = "00000000-0000-0000-0000-000000000001"
)

type User struct {
	ID        uuid.UUID `json:"id"`
	Email     string    `json:"email"`
	Password  string    `json:"-"`
	Role      Role      `json:"role"`
	CreatedAt time.Time `json:"createdAt"`
}

// проверка валидности email
func IsValidEmail(email string) bool {
	_, err := mail.ParseAddress(email)
	return err == nil
}
