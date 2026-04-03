package handler

import (
	"log/slog"

	"github.com/gofiber/fiber/v2"
)

type InfoHandler struct {
	logger *slog.Logger
}

func NewInfoHandler(logger *slog.Logger) *InfoHandler {
	return &InfoHandler{
		logger: logger,
	}
}

// Info godoc
// @Summary returns 200 status for all
// @Success 200
// @Router /_info [get]
func (i *InfoHandler) Info(c *fiber.Ctx) error {
	i.logger.Info("got info")
	return c.SendStatus(fiber.StatusOK)
}
