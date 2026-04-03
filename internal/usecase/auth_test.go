package usecase

import (
	"context"
	"testing"

	"github.com/booking_service/internal/config"
	"github.com/booking_service/internal/domain/entity"
	"github.com/booking_service/internal/repository"
	"github.com/booking_service/internal/usecase/mocks"
	"github.com/booking_service/pkg/jwt"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"golang.org/x/crypto/bcrypt"
)

func TestAuthUsecase_DummyLogin(t *testing.T) {
	tests := []struct {
		name          string
		role          entity.Role
		expectedError error
		wantToken     bool
		expectedUUID  string
	}{
		{
			name:          "invalid role",
			role:          entity.Role("invalid role"),
			expectedError: ErrInvalidRole,
			wantToken:     false,
		},
		{
			name:          "success admin login",
			role:          entity.RoleAdmin,
			expectedError: nil,
			wantToken:     true,
			expectedUUID:  entity.DummyAdminID,
		},
		{
			name:          "success user login",
			role:          entity.RoleUser,
			expectedError: nil,
			wantToken:     true,
			expectedUUID:  entity.DummyUserID,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {

			cfg, err := config.MustLoad()
			if err != nil {
				t.Fatalf("failed load config")
			}
			jwtServ := jwt.NewJWTService(&cfg.JWT)

			uc := NewAuthUseCase(jwtServ, nil)

			token, err := uc.DummyLogin(string(tt.role))

			if tt.expectedError != nil {
				assert.ErrorIs(t, err, tt.expectedError)
				assert.Empty(t, token)
			} else {
				assert.NoError(t, err)
				assert.NotEmpty(t, token)

				// проверим токен на содержание дефолтных uuid
				claims, err := jwtServ.VerifyToken(token)
				assert.NoError(t, err)
				assert.Equal(t, tt.expectedUUID, claims.UserID)
			}

		})
	}
}

func TestAuthUsecase_Register(t *testing.T) {
	tests := []struct {
		name        string
		email       string
		password    string
		role        entity.Role
		setupMocks  func(*mocks.MockUserRepository)
		expectedErr error
		expectUser  bool
	}{
		{
			name:        "empty email",
			email:       "",
			password:    "pass",
			role:        entity.RoleUser,
			setupMocks:  func(*mocks.MockUserRepository) {},
			expectedErr: ErrEmailRequired,
			expectUser:  false,
		},
		{
			name:        "invalid email",
			email:       "bademail",
			password:    "pass",
			role:        entity.RoleUser,
			setupMocks:  func(*mocks.MockUserRepository) {},
			expectedErr: ErrInvalidEmail,
			expectUser:  false,
		},
		{
			name:        "empty password",
			email:       "test@mail.com",
			password:    "",
			role:        entity.RoleUser,
			setupMocks:  func(*mocks.MockUserRepository) {},
			expectedErr: ErrPasswordRequired,
			expectUser:  false,
		},
		{
			name:        "invalid role",
			email:       "test@mail.com",
			password:    "123456",
			role:        entity.Role("invalid"),
			setupMocks:  func(*mocks.MockUserRepository) {},
			expectedErr: ErrInvalidRole,
			expectUser:  false,
		},
		{
			name:     "user already exists",
			email:    "test@mail.com",
			password: "123456",
			role:     entity.RoleUser,
			setupMocks: func(m *mocks.MockUserRepository) {
				m.On("UserExistsByEmail", mock.Anything, "test@mail.com").Return(true, nil)
			},
			expectedErr: ErrUserAlreadyExists,
			expectUser:  false,
		},
		{
			name:     "successful registration",
			email:    "test@mail.com",
			password: "123456",
			role:     entity.RoleUser,
			setupMocks: func(m *mocks.MockUserRepository) {
				m.On("UserExistsByEmail", mock.Anything, "test@mail.com").Return(false, nil)
				m.On("CreateUser", mock.Anything, mock.MatchedBy(func(u *entity.User) bool {
					return u.Email == "test@mail.com" && u.Role == entity.RoleUser
				})).Return(nil)
			},
			expectUser: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockUser := new(mocks.MockUserRepository)
			if tt.setupMocks != nil {
				tt.setupMocks(mockUser)
			}

			mockTx := &mocks.MockTxRepo{MockUserRepo: mockUser}
			mockTxManager := &mocks.MockTxManager{TxRepo: mockTx}

			cfg, err := config.MustLoad()
			if err != nil {
				t.Fatalf("failed load config")
			}
			jwtServ := jwt.NewJWTService(&cfg.JWT)
			uc := NewAuthUseCase(jwtServ, mockTxManager)

			user, err := uc.Register(context.Background(), tt.email, tt.password, string(tt.role))

			if tt.expectedErr != nil {
				assert.ErrorIs(t, err, tt.expectedErr)
				assert.Nil(t, user)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, user)
				assert.Equal(t, tt.email, user.Email)
				assert.Equal(t, tt.role, user.Role)

				// проверим захэшированность пароля
				err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(tt.password))
				assert.NoError(t, err, "password must be hashed")
			}

			mockUser.AssertExpectations(t)
		})
	}
}

func TestAuthUsecase_Login(t *testing.T) {

	hashedPassword, _ := bcrypt.GenerateFromPassword([]byte("123456"), bcrypt.DefaultCost)
	testUser := &entity.User{
		ID:       uuid.New(),
		Email:    "user@mail.com",
		Password: string(hashedPassword),
		Role:     entity.RoleUser,
	}

	tests := []struct {
		name        string
		email       string
		password    string
		setupMocks  func(*mocks.MockUserRepository)
		expectedErr error
		expectToken bool
	}{
		{
			name:     "user not found",
			email:    "user@mail.com",
			password: "123456",
			setupMocks: func(userMock *mocks.MockUserRepository) {
				userMock.On("GetUserByEmail", mock.Anything, "user@mail.com").
					Return(nil, repository.ErrUserNotFound)
			},
			expectedErr: ErrInvalidEmailOrPassword,
			expectToken: false,
		},
		{
			name:     "wrong password",
			email:    "user@mail.com",
			password: "wrong_password",
			setupMocks: func(userMock *mocks.MockUserRepository) {
				userMock.On("GetUserByEmail", mock.Anything, "user@mail.com").
					Return(testUser, nil)
			},
			expectedErr: ErrInvalidEmailOrPassword,
			expectToken: false,
		},
		{
			name:     "successful login",
			email:    "user@mail.com",
			password: "123456",
			setupMocks: func(userMock *mocks.MockUserRepository) {
				userMock.On("GetUserByEmail", mock.Anything, "user@mail.com").
					Return(testUser, nil)
			},
			expectedErr: nil,
			expectToken: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockUser := new(mocks.MockUserRepository)
			if tt.setupMocks != nil {
				tt.setupMocks(mockUser)
			}

			mockTx := &mocks.MockTxRepo{MockUserRepo: mockUser}
			mockTxManager := &mocks.MockTxManager{TxRepo: mockTx}

			cfg, err := config.MustLoad()
			if err != nil {
				t.Fatalf("failed load config")
			}
			jwtServ := jwt.NewJWTService(&cfg.JWT)
			uc := NewAuthUseCase(jwtServ, mockTxManager)

			token, err := uc.Login(context.Background(), tt.email, tt.password)

			if tt.expectedErr != nil {
				assert.ErrorIs(t, err, tt.expectedErr)
				assert.Empty(t, token)
			} else {
				assert.NoError(t, err)
				assert.NotEmpty(t, token)
				// проверка токена на содержание правильного UserID
				claims, err := authUC.JWTService().VerifyToken(token)
				assert.NoError(t, err)
				assert.Equal(t, userID, claims.UserID)
				assert.Equal(t, string(entity.RoleUser), claims.Role)

			}

			mockUser.AssertExpectations(t)
		})
	}
}
