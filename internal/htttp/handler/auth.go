package handler

import (
	"log/slog"

	"github.com/booking_service/internal/htttp/dto"
	"github.com/booking_service/internal/usecase"
	"github.com/gofiber/fiber/v2"
)

type AuthHandler struct {
	authUseCase usecase.AuthUseCase
	logger      *slog.Logger
}

func NewAuthHandler(logger *slog.Logger, authUseCase usecase.AuthUseCase) *AuthHandler {
	return &AuthHandler{
		authUseCase: authUseCase,
		logger:      logger,
	}
}

// DummyLogin godoc
// @Summary Dummy login
// @Description Returns JWT with fixed userID for [admin,user] role.
// @Tags auth
// @Accept json
// @Produce json
// @Param dummyLogin body dto.DummyLoginRequest true "Dummy login"
// @Success 200 {object} dto.Token
// @Failure 400 {object} dto.ErrorResponse
// @Failure 500 {object} dto.InternalErrorResponse
// @Router /dummyLogin [post]
func (a *AuthHandler) DummyLogin(c *fiber.Ctx) error {
	var dummyLoginReq dto.DummyLoginRequest

	err := c.BodyParser(&dummyLoginReq)
	if err != nil {
		a.logger.Error("failed dummy login", "error", err)
		return c.Status(fiber.StatusBadRequest).JSON(dto.NewErrorResponse(dto.CodeInvalidRequest, "invalid request"))
	}

	token, err := a.authUseCase.DummyLogin(dummyLoginReq.Role)
	if err != nil {
		a.logger.Error("failed dummy login", "error", err, "request", dummyLoginReq)
		return generateStatusCodeAndError(c, err)
	}

	a.logger.Info("token generated", "user", dummyLoginReq)
	return c.Status(fiber.StatusOK).JSON(dto.Token{Token: token})
}

// Register godoc
// @Summary Register user
// @Tags auth
// @Accept json
// @Produce json
// @Param registerRequest body dto.RegisterUserRequest true "Register request"
// @Success 201 {object} dto.RegisterUserResponse
// @Failure 400 {object} dto.ErrorResponse
// @Failure 500 {object} dto.InternalErrorResponse
// @Router /register [post]
func (a *AuthHandler) Register(c *fiber.Ctx) error {
	var registerReq dto.RegisterUserRequest

	err := c.BodyParser(&registerReq)
	if err != nil {
		a.logger.Error("failed register", "error", err)
		return c.Status(fiber.StatusBadRequest).JSON(dto.NewErrorResponse(dto.CodeInvalidRequest, "invalid request"))
	}

	ctx := c.Context()

	user, err := a.authUseCase.Register(ctx, registerReq.Email, registerReq.Password, registerReq.Role)
	if err != nil {
		a.logger.Error("failed register", "error", err, "email", registerReq.Email)
		return generateStatusCodeAndError(c, err)
	}

	a.logger.Info("user registered", "email", registerReq.Email)
	return c.Status(fiber.StatusCreated).JSON(dto.RegisterUserResponse{User: *user})
}

// Login godoc
// @Summary Login user
// @Tags auth
// @Accept json
// @Produce json
// @Param loginRequest body dto.LoginUserRequest true "Login user"
// @Success 200 {object} dto.Token
// @Failure 401 {object} dto.ErrorResponse
// @Failure 500 {object} dto.InternalErrorResponse
// @Router /login [post]
func (a *AuthHandler) Login(c *fiber.Ctx) error {
	var loginReq dto.LoginUserRequest

	err := c.BodyParser(&loginReq)
	if err != nil {
		a.logger.Error("failed login", "error", err)
		return c.Status(fiber.StatusBadRequest).JSON(dto.NewErrorResponse(dto.CodeInvalidRequest, "invalid request"))
	}

	ctx := c.Context()

	token, err := a.authUseCase.Login(ctx, loginReq.Email, loginReq.Password)
	if err != nil {
		a.logger.Error("failed login", "error", err, "email", loginReq.Email)
		return generateStatusCodeAndError(c, err)
	}

	a.logger.Info("user logged in", "email", loginReq.Email)
	return c.Status(fiber.StatusOK).JSON(dto.Token{Token: token})
}
