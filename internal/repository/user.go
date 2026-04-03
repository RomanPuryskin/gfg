package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/booking_service/internal/domain/entity"
	"github.com/jackc/pgx/v5"
)

var (
	ErrUserNotFound = errors.New("user not found")
)

type UserRepository interface {
	CreateUser(ctx context.Context, user *entity.User) error
	UserExistsByEmail(ctx context.Context, email string) (bool, error)
	GetUserByEmail(ctx context.Context, email string) (*entity.User, error)
}

type userRepository struct {
	db querier
}

func NewUserRepository(db querier) *userRepository {
	return &userRepository{db: db}
}

func (u *userRepository) CreateUser(ctx context.Context, user *entity.User) error {
	query := `INSERT INTO "user" (id , email , password , role , created_at)
			  VALUES ($1, $2, $3, $4, $5)`

	_, err := u.db.Exec(ctx, query, user.ID, user.Email, user.Password, user.Role, user.CreatedAt)
	if err != nil {
		return fmt.Errorf("[userRepo | CreateUser]: %w", err)
	}

	return nil
}

func (u *userRepository) UserExistsByEmail(ctx context.Context, email string) (bool, error) {
	query := `SELECT EXISTS(SELECT 1 FROM "user" WHERE email = $1)`

	var exists bool
	err := u.db.QueryRow(ctx, query, email).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("[userRepo | UserExistsByEmail]: %w", err)
	}

	return exists, nil
}

func (u *userRepository) GetUserByEmail(ctx context.Context, email string) (*entity.User, error) {
	var user entity.User

	query := `SELECT id, email, password, role, created_at
			  from "user"
			  WHERE email = $1`

	err := u.db.QueryRow(ctx, query, email).Scan(&user.ID, &user.Email, &user.Password, &user.Role, &user.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrUserNotFound
		}
		return nil, fmt.Errorf("[userRepo | GetUserByEmail]: %w", err)
	}

	return &user, nil
}
