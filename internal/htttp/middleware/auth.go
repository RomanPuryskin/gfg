package middleware

import (
	"errors"
	"fmt"
	"log/slog"
	"strings"

	"github.com/booking_service/internal/htttp/dto"
	"github.com/booking_service/pkg/jwt"
	"github.com/gofiber/fiber/v2"
)

type MiddlewareService struct {
	jwtServ *jwt.JWTService
	logger  *slog.Logger
}

func NewMiddlewareService(jwtServ *jwt.JWTService, logger *slog.Logger) *MiddlewareService {
	return &MiddlewareService{
		jwtServ: jwtServ,
		logger:  logger,
	}
}

func (m *MiddlewareService) AuthMiddleware() fiber.Handler {
	return func(c *fiber.Ctx) error {
		authHeader := c.Get("Authorization")
		if authHeader == "" {
			m.logger.Error("failed auth", "error", "empty header")
			return c.Status(fiber.StatusUnauthorized).JSON(dto.NewErrorResponse(dto.CodeUnauthorized, "empty auth header"))
		}

		// проверка заголовка Bearer
		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || parts[0] != "Bearer" {
			m.logger.Error("failed auth", "error", "invalid header")
			return c.Status(fiber.StatusUnauthorized).JSON(dto.NewErrorResponse(dto.CodeUnauthorized, "invalid auth header"))
		}

		tokenString := parts[1]

		// проверка токена на валидность и срок действия
		claims, err := m.jwtServ.VerifyToken(tokenString)
		if err != nil {
			m.logger.Error("failed auth", "error", err, "token", tokenString)
			switch {
			case errors.Is(err, jwt.ErrInvalidToken):
				return c.Status(fiber.StatusUnauthorized).JSON(dto.NewErrorResponse(dto.CodeUnauthorized, "invalid token"))
			case errors.Is(err, jwt.ErrExpiredToken):
				return c.Status(fiber.StatusUnauthorized).JSON(dto.NewErrorResponse(dto.CodeUnauthorized, "token expired"))
			default:
				return c.Status(fiber.StatusInternalServerError).JSON(dto.NewInternalErrorResponse("internal server error"))
			}
		}

		// загрузим в контекст
		c.Locals("user_id", claims.UserID)
		c.Locals("role", claims.Role)

		return c.Next()
	}
}

func (m *MiddlewareService) RequreRole(roles ...string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		role, ok := c.Locals("role").(string)
		if !ok {
			m.logger.Error("failed auth", "error", "empty role")
			return c.Status(fiber.StatusForbidden).JSON(dto.NewErrorResponse(dto.CodeForbidden, "role required"))
		}

		for _, rol := range roles {
			if rol == role {
				return c.Next()
			}
		}

		m.logger.Error("failed auth", "error", fmt.Sprintf("roles reqiured: %v", roles))
		return c.Status(fiber.StatusForbidden).JSON(dto.NewErrorResponse(dto.CodeForbidden, "forbidden"))
	}
}
