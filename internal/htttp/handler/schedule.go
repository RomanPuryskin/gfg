package handler

import (
	"log/slog"

	"github.com/booking_service/internal/htttp/dto"
	"github.com/booking_service/internal/usecase"
	"github.com/gofiber/fiber/v2"
)

type ScheduleHandler struct {
	scheduleUseCase usecase.ScheduleUseCase
	logger          *slog.Logger
}

func NewScheduleHandler(logger *slog.Logger, scheduleUseCase usecase.ScheduleUseCase) *ScheduleHandler {
	return &ScheduleHandler{
		scheduleUseCase: scheduleUseCase,
		logger:          logger,
	}
}

// CreateSchedule godoc
// @Summary Create room schedule
// @Tags schedules
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param roomId path string true "Room ID UUID format"
// @Param schedule body dto.CreateScheduleRequest true "Create schedule request"
// @Success 201 {object} dto.CreateScheduleResponse
// @Failure 400 {object} dto.ErrorResponse
// @Failure 401 {object} dto.ErrorResponse
// @Failure 403 {object} dto.ErrorResponse
// @Failure 404 {object} dto.ErrorResponse
// @Failure 409 {object} dto.ErrorResponse
// @Failure 500 {object} dto.InternalErrorResponse
// @Router /rooms/{roomId}/schedule/create [post]
func (s *ScheduleHandler) CreateSchedule(c *fiber.Ctx) error {
	roomId := c.Params("roomId")

	var req dto.CreateScheduleRequest
	err := c.BodyParser(&req)
	if err != nil {
		s.logger.Error("failed create schedule", "error", err)
		return c.Status(fiber.StatusBadRequest).JSON(dto.NewErrorResponse(dto.CodeInvalidRequest, "invalid request"))
	}

	if roomId != req.RoomID {
		s.logger.Error("failed create schedule", "error", "not equal roomId's")
		return c.Status(fiber.StatusBadRequest).JSON(dto.NewErrorResponse(dto.CodeInvalidRequest, "not equal roomId's"))
	}

	ctx := c.Context()
	schedule, err := s.scheduleUseCase.CreateSchedule(ctx, req.RoomID, req.DaysOfWeek, req.StartTime, req.EndTime)
	if err != nil {
		s.logger.Error("failed create schedule", "error", err, "request", req)
		return generateStatusCodeAndError(c, err)
	}

	s.logger.Info("schedule for room created", "room", roomId, "schedule", schedule)
	return c.Status(fiber.StatusCreated).JSON(dto.CreateScheduleResponse{Schedule: *schedule})
}
