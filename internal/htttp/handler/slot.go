package handler

import (
	"log/slog"

	"github.com/booking_service/internal/htttp/dto"
	"github.com/booking_service/internal/usecase"
	"github.com/gofiber/fiber/v2"
)

type SlotHandler struct {
	slotUseCase usecase.SlotUseCase
	logger      *slog.Logger
}

func NewSlotHandler(logger *slog.Logger, slotUseCase usecase.SlotUseCase) *SlotHandler {
	return &SlotHandler{
		slotUseCase: slotUseCase,
		logger:      logger,
	}
}

// GetAvailableSlots godoc
// @Summary List available slots on date
// @Tags slots
// @Produce json
// @Security BearerAuth
// @Param roomId path string true "Room ID UUID format"
// @Param date query string true "Date in YYYY-MM-DD format"
// @Success 200 {object} dto.GetAvaliableSlotsResponse
// @Failure 400 {object} dto.ErrorResponse
// @Failure 401 {object} dto.ErrorResponse
// @Failure 404 {object} dto.ErrorResponse
// @Failure 500 {object} dto.InternalErrorResponse
// @Router /rooms/{roomId}/slots/list [get]
func (s *SlotHandler) GetAvaliableSlots(c *fiber.Ctx) error {

	roomId := c.Params("roomId")

	dateStr := c.Query("date")
	if dateStr == "" {
		s.logger.Error("failed get slots, date required")
		return c.Status(fiber.StatusBadRequest).JSON(dto.NewErrorResponse(dto.CodeInvalidRequest, "date required"))
	}

	ctx := c.Context()

	slots, err := s.slotUseCase.GetAvaliableSlots(ctx, roomId, dateStr)
	if err != nil {
		s.logger.Error("failed get slots", "error", err, "room", roomId, "date", dateStr)
		return generateStatusCodeAndError(c, err)
	}

	s.logger.Info("got avaliable slots", "room", roomId, "date", dateStr)

	return c.Status(fiber.StatusOK).JSON(dto.GetAvaliableSlotsResponse{Slots: slots})
}
