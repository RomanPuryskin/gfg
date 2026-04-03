package handler

import (
	"log/slog"

	"github.com/booking_service/internal/htttp/dto"
	"github.com/booking_service/internal/usecase"
	"github.com/gofiber/fiber/v2"
)

type RoomHandler struct {
	roomUseCase usecase.RoomUseCase
	logger      *slog.Logger
}

func NewRoomHandler(logger *slog.Logger, roomUseCase usecase.RoomUseCase) *RoomHandler {
	return &RoomHandler{
		roomUseCase: roomUseCase,
		logger:      logger,
	}
}

// CreateRoom godoc
// @Summary Create room
// @Tags rooms
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param createRoom body dto.CreateRoomRequest true "Create room request"
// @Success 201 {object} dto.CreateRoomResponse
// @Failure 400 {object} dto.ErrorResponse
// @Failure 401 {object} dto.ErrorResponse
// @Failure 403 {object} dto.ErrorResponse
// @Failure 500 {object} dto.InternalErrorResponse
// @Router /rooms/create [post]
func (r *RoomHandler) CreateRoom(c *fiber.Ctx) error {
	var roomReq dto.CreateRoomRequest

	err := c.BodyParser(&roomReq)
	if err != nil {
		r.logger.Error("failed create room", "error", err)
		return c.Status(fiber.StatusBadRequest).JSON(dto.NewErrorResponse(dto.CodeInvalidRequest, "invalid request"))
	}

	ctx := c.Context()
	room, err := r.roomUseCase.CreateRoom(ctx, roomReq.Name, roomReq.Description, roomReq.Capacity)
	if err != nil {
		r.logger.Error("failed create room", "error", err, "request", roomReq)
		return generateStatusCodeAndError(c, err)
	}

	r.logger.Info("room created", "room", room)
	return c.Status(fiber.StatusCreated).JSON(dto.CreateRoomResponse{Room: *room})
}

// RoomsList godoc
// @Summary returns all rooms
// @Tags rooms
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {array} dto.ListRoomsResponse
// @Failure 401 {object} dto.ErrorResponse
// @Failure 500 {object} dto.InternalErrorResponse
// @Router /rooms/list [get]
func (r *RoomHandler) RoomsList(c *fiber.Ctx) error {

	ctx := c.Context()
	rooms, err := r.roomUseCase.GetRoomList(ctx)
	if err != nil {
		r.logger.Error("failed get room list", "error", err)
		return generateStatusCodeAndError(c, err)
	}

	r.logger.Info("got room list")
	return c.Status(fiber.StatusOK).JSON(dto.ListRoomsResponse{Rooms: rooms})
}
