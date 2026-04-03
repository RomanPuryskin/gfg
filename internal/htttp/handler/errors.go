package handler

import (
	"errors"

	"github.com/booking_service/internal/htttp/dto"
	"github.com/booking_service/internal/usecase"
	"github.com/gofiber/fiber/v2"
)

func generateStatusCodeAndError(c *fiber.Ctx, err error) error {
	switch {
	case errors.Is(err, usecase.ErrInvalidRole):
		return c.Status(fiber.StatusBadRequest).JSON(dto.NewErrorResponse(dto.CodeInvalidRequest, "invalid role, requred: [admin, user]"))

	case errors.Is(err, usecase.ErrEmailRequired):
		return c.Status(fiber.StatusBadRequest).JSON(dto.NewErrorResponse(dto.CodeInvalidRequest, "email required"))

	case errors.Is(err, usecase.ErrInvalidEmail):
		return c.Status(fiber.StatusBadRequest).JSON(dto.NewErrorResponse(dto.CodeInvalidRequest, "invalid email"))

	case errors.Is(err, usecase.ErrPasswordRequired):
		return c.Status(fiber.StatusBadRequest).JSON(dto.NewErrorResponse(dto.CodeInvalidRequest, "password required"))

	case errors.Is(err, usecase.ErrUserAlreadyExists):
		return c.Status(fiber.StatusBadRequest).JSON(dto.NewErrorResponse(dto.CodeInvalidRequest, "user already exists"))

	case errors.Is(err, usecase.ErrInvalidEmailOrPassword):
		return c.Status(fiber.StatusUnauthorized).JSON(dto.NewErrorResponse(dto.CodeUnauthorized, "invalid email or password"))

	case errors.Is(err, usecase.ErrRoomNameRequired):
		return c.Status(fiber.StatusBadRequest).JSON(dto.NewErrorResponse(dto.CodeInvalidRequest, "room name required"))

	case errors.Is(err, usecase.ErrInvalidRoomID):
		return c.Status(fiber.StatusBadRequest).JSON(dto.NewErrorResponse(dto.CodeInvalidRequest, "invalid roomID"))

	case errors.Is(err, usecase.ErrInvalidDays):
		return c.Status(fiber.StatusBadRequest).JSON(dto.NewErrorResponse(dto.CodeInvalidRequest, "invalid days"))

	case errors.Is(err, usecase.ErrInvalidTimeFormat):
		return c.Status(fiber.StatusBadRequest).JSON(dto.NewErrorResponse(dto.CodeInvalidRequest, "invalid time format"))

	case errors.Is(err, usecase.ErrInvalidTimeInterval):
		return c.Status(fiber.StatusBadRequest).JSON(dto.NewErrorResponse(dto.CodeInvalidRequest, "invalid time interval"))

	case errors.Is(err, usecase.ErrRoomNotFound):
		return c.Status(fiber.StatusNotFound).JSON(dto.NewErrorResponse(dto.CodeNotFound, "room not found"))

	case errors.Is(err, usecase.ErrScheduleAlreadyExists):
		return c.Status(fiber.StatusConflict).JSON(dto.NewErrorResponse(dto.CodeScheduleExists, "schedule for this room already exists and cannot be changed"))

	case errors.Is(err, usecase.ErrRoomNotFound):
		return c.Status(fiber.StatusNotFound).JSON(dto.NewErrorResponse(dto.CodeNotFound, "room not found"))

	case errors.Is(err, usecase.ErrInvalidUserID):
		return c.Status(fiber.StatusBadRequest).JSON(dto.NewErrorResponse(dto.CodeInvalidRequest, "invalid userID"))

	case errors.Is(err, usecase.ErrInvalidSlotID):
		return c.Status(fiber.StatusBadRequest).JSON(dto.NewErrorResponse(dto.CodeInvalidRequest, "invalid slotID"))

	case errors.Is(err, usecase.ErrSlotNotFound):
		return c.Status(fiber.StatusNotFound).JSON(dto.NewErrorResponse(dto.CodeNotFound, "slot not found"))

	case errors.Is(err, usecase.ErrSlotExpired):
		return c.Status(fiber.StatusBadRequest).JSON(dto.NewErrorResponse(dto.CodeInvalidRequest, "slot expired"))

	case errors.Is(err, usecase.ErrInvalidBookingID):
		return c.Status(fiber.StatusBadRequest).JSON(dto.NewErrorResponse(dto.CodeInvalidRequest, "invalid bookingID"))

	case errors.Is(err, usecase.ErrBookingNotFound):
		return c.Status(fiber.StatusNotFound).JSON(dto.NewErrorResponse(dto.CodeNotFound, "booking not found"))

	case errors.Is(err, usecase.ErrAnotherUserBooking):
		return c.Status(fiber.StatusForbidden).JSON(dto.NewErrorResponse(dto.CodeForbidden, "cannot cancel another user's booking"))

	case errors.Is(err, usecase.ErrSlotBooked):
		return c.Status(fiber.StatusConflict).JSON(dto.NewErrorResponse(dto.CodeSlotAlreadyBooked, "slot is already booked"))

	case errors.Is(err, usecase.ErrInvalidDateFormat):
		return c.Status(fiber.StatusBadRequest).JSON(dto.NewErrorResponse(dto.CodeInvalidRequest, "invalid date format"))
	default:
		return c.Status(fiber.StatusInternalServerError).JSON(dto.NewInternalErrorResponse("internal server error"))
	}
}
