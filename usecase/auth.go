package usecase

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/booking_service/internal/domain/entity"
	"github.com/booking_service/internal/repository"
	"github.com/booking_service/pkg/jwt"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

var (
	ErrInvalidRole            = errors.New("invalid role")
	ErrEmailRequired          = errors.New("email required")
	ErrInvalidEmail           = errors.New("invalid email")
	ErrInvalidEmailOrPassword = errors.New("invalid email or password")
	ErrPasswordRequired       = errors.New("password required")
	ErrUserAlreadyExists      = errors.New("user already exists")
)

type AuthUseCase interface {
	DummyLogin(role string) (string, error)
	Register(ctx context.Context, email, password, role string) (*entity.User, error)
	Login(ctx context.Context, email, password string) (string, error)
}

type authUseCase struct {
	jwtServ   *jwt.JWTService
	txManager repository.TxManager
}

func NewAuthUseCase(jwtService *jwt.JWTService, txManager repository.TxManager) *authUseCase {
	return &authUseCase{
		jwtServ:   jwtService,
		txManager: txManager,
	}
}

func (a *authUseCase) DummyLogin(role string) (string, error) {
	if entity.Role(role) != entity.RoleAdmin && entity.Role(role) != entity.RoleUser {
		return "", ErrInvalidRole
	}

	var userID uuid.UUID
	if entity.Role(role) == entity.RoleAdmin {
		userID, _ = uuid.Parse(entity.DummyAdminID)
	} else {
		userID, _ = uuid.Parse(entity.DummyUserID)
	}

	token, err := a.jwtServ.GenerateToken(userID, string(role))
	if err != nil {
		return "", fmt.Errorf("failed generate token: %w", err)
	}

	return token, err
}

func (a *authUseCase) Register(ctx context.Context, email, password, role string) (*entity.User, error) {

	if email == "" {
		return nil, ErrEmailRequired
	}

	if !entity.IsValidEmail(email) {
		return nil, ErrInvalidEmail
	}

	if password == "" {
		return nil, ErrPasswordRequired
	}

	if entity.Role(role) != entity.RoleAdmin && entity.Role(role) != entity.RoleUser {
		return nil, ErrInvalidRole
	}

	var user *entity.User

	// выполним регистрацию
	err := a.txManager.WithTx(ctx, func(tx repository.TxRepository) error {
		// проверим есть ли уже пользователь с таким email
		exists, err := tx.Users().UserExistsByEmail(ctx, email)
		if err != nil {
			return fmt.Errorf("[auth useCase | register]: %w", err)
		}

		if exists {
			return ErrUserAlreadyExists
		}

		// создадим пароль
		hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
		if err != nil {
			return fmt.Errorf("[auth useCase | register]: %w", err)
		}

		userToCreate := &entity.User{
			ID:        uuid.New(),
			Email:     email,
			Password:  string(hashedPassword),
			Role:      entity.Role(role),
			CreatedAt: time.Now().UTC(),
		}

		err = tx.Users().CreateUser(ctx, userToCreate)
		if err != nil {
			return fmt.Errorf("[auth useCase | register]: %w", err)
		}

		user = userToCreate
		return nil
	})

	if err != nil {
		return nil, err
	}

	return user, nil
}

func (a *authUseCase) Login(ctx context.Context, email, password string) (string, error) {
	// найдем пользователя
	var user entity.User

	err := a.txManager.WithTx(ctx, func(tx repository.TxRepository) error {
		us, err := tx.Users().GetUserByEmail(ctx, email)
		if err != nil {
			if errors.Is(err, repository.ErrUserNotFound) {
				return ErrInvalidEmailOrPassword
			}
			return fmt.Errorf("[auth useCase | login]: %w", err)
		}

		user = *us

		return nil
	})
	if err != nil {
		return "", err
	}

	// сравним пароли
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
		return "", ErrInvalidEmailOrPassword
	}

	// сгенерируем токен
	token, err := a.jwtServ.GenerateToken(user.ID, string(user.Role))
	if err != nil {
		return "", fmt.Errorf("[auth useCase | login]: %w", err)
	}

	return token, nil
}
