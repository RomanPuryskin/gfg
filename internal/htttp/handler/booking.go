package handler

import (
	"log/slog"
	"strconv"

	"github.com/booking_service/internal/htttp/dto"
	"github.com/booking_service/internal/usecase"
	"github.com/gofiber/fiber/v2"
)

type BookingHandler struct {
	bookingUseCase usecase.BookingUseCase
	logger         *slog.Logger
}

func NewBookingHandler(logger *slog.Logger, bookingUseCase usecase.BookingUseCase) *BookingHandler {
	return &BookingHandler{
		bookingUseCase: bookingUseCase,
		logger:         logger,
	}
}

// CreateBooking godoc
// @Summary Create booking
// @Description creates new booking and returns it
// @Tags bookings
// @Accept json
// @Produce json
// @Param booking body dto.CreateBookingRequest true "Create booking request"
// @Success 201 {object} dto.CreateBookingResponse
// @Failure 400 {object} dto.ErrorResponse
// @Failure 401 {object} dto.ErrorResponse
// @Failure 403 {object} dto.ErrorResponse
// @Failure 404 {object} dto.ErrorResponse
// @Failure 409 {object} dto.ErrorResponse
// @Failure 500 {object} dto.InternalErrorResponse
// @Security BearerAuth
// @Router /bookings/create [post]
func (b *BookingHandler) CreateBooking(c *fiber.Ctx) error {

	userId, _ := c.Locals("user_id").(string) // точно должен быть ( проверили в middleware )

	var createBookingReq dto.CreateBookingRequest

	err := c.BodyParser(&createBookingReq)
	if err != nil {
		b.logger.Error("failed create booking", "error", err)
		return c.Status(fiber.StatusBadRequest).JSON(dto.NewErrorResponse(dto.CodeInvalidRequest, "invalid request"))
	}

	ctx := c.Context()

	bookingResp, err := b.bookingUseCase.CreateBooking(ctx, userId, createBookingReq.SlotID, createBookingReq.CreateCOnferenceLink)
	if err != nil {
		b.logger.Error("failed create booking", "error", err, "request", createBookingReq)
		return generateStatusCodeAndError(c, err)
	}

	b.logger.Info("booking created", "booking", bookingResp)
	return c.Status(fiber.StatusCreated).JSON(dto.CreateBookingResponse{Booking: *bookingResp})
}

// CancelBooking godoc
// @Summary Cancel booking
// @Description cancel booking by bookingId
// @Tags bookings
// @Produce json
// @Param bookingId path string true "Booking ID UUID format"
// @Success 200 {object} dto.CreateBookingResponse
// @Failure 400 {object} dto.ErrorResponse
// @Failure 401 {object} dto.ErrorResponse
// @Failure 403 {object} dto.ErrorResponse
// @Failure 404 {object} dto.ErrorResponse
// @Failure 500 {object} dto.InternalErrorResponse
// @Security BearerAuth
// @Router /bookings/{bookingId}/cancel [post]
func (b *BookingHandler) CancelBooking(c *fiber.Ctx) error {
	bookingId := c.Params("bookingId")
	userId, _ := c.Locals("user_id").(string) // точно должен быть ( проверили в middleware )

	ctx := c.Context()
	booking, err := b.bookingUseCase.CancelBooking(ctx, bookingId, userId)
	if err != nil {
		b.logger.Error("failed cancel booking", "error", err)
		return generateStatusCodeAndError(c, err)
	}

	b.logger.Info("booking cancelled", "booking", booking)
	return c.Status(fiber.StatusOK).JSON(dto.CreateBookingResponse{Booking: *booking})
}

// GetUserBookings dogoc
// @Summary List user's bookings
// @Description returns user's bookings list only on future slots
// @Tags bookings
// @Produce json
// @Success 200 {object} dto.UserBookingsResponse
// @Failure 401 {object} dto.ErrorResponse
// @Failure 403 {object} dto.ErrorResponse
// @Failure 500 {object} dto.InternalErrorResponse
// @Security BearerAuth
// @Router /bookings/my [get]
func (b *BookingHandler) GetUserBookings(c *fiber.Ctx) error {
	userId, _ := c.Locals("user_id").(string) // точно должен быть ( проверили в middleware )

	ctx := c.Context()

	bookings, err := b.bookingUseCase.GetUserBookings(ctx, userId)
	if err != nil {
		b.logger.Error("failed get user's bookings", "error", err)
		return generateStatusCodeAndError(c, err)
	}

	b.logger.Info("got user's bookings", "bookings", bookings)
	return c.Status(fiber.StatusOK).JSON(dto.UserBookingsResponse{Bookings: bookings})
}

// GetAllBookings dogoc
// @Summary List all bookings
// @Description returns all bookings with pagination
// @Tags bookings
// @Produce json
// @Param page query int false "Page number (>=1)" default(1)
// @Param pageSize query int false "Page size (1..100)" default(20)
// @Success 200 {object} dto.GetAllBookingsResponse
// @Failure 400 {object} dto.ErrorResponse
// @Failure 401 {object} dto.ErrorResponse
// @Failure 403 {object} dto.ErrorResponse
// @Failure 500 {object} dto.InternalErrorResponse
// @Security BearerAuth
// @Router /bookings/list [get]
func (b *BookingHandler) GetAllBookings(c *fiber.Ctx) error {

	var pageInt int
	page := c.Params("page")
	if page == "" {
		pageInt = dto.PageBookingDefault
	} else {
		p, err := strconv.Atoi(page)
		if err != nil {
			b.logger.Error("failed create booking", "error", err)
			return c.Status(fiber.StatusBadRequest).JSON(dto.NewErrorResponse(dto.CodeInvalidRequest, "invalid page value"))
		}
		if p < 1 {
			b.logger.Error("failed create booking", "error", err)
			return c.Status(fiber.StatusBadRequest).JSON(dto.NewErrorResponse(dto.CodeInvalidRequest, "invalid page value"))
		}

		pageInt = p
	}

	var pageSizeInt int
	pageSize := c.Params("pageSize")
	if pageSize == "" {
		pageSizeInt = dto.PageSizeBookingDefault
	} else {
		p, err := strconv.Atoi(pageSize)
		if err != nil {
			b.logger.Error("failed create booking", "error", err)
			return c.Status(fiber.StatusBadRequest).JSON(dto.NewErrorResponse(dto.CodeInvalidRequest, "invalid pageSize value"))
		}
		if p < dto.PageSizeMinimum || p > dto.PageSizeMaximum {
			b.logger.Error("failed create booking", "error", err)
			return c.Status(fiber.StatusBadRequest).JSON(dto.NewErrorResponse(dto.CodeInvalidRequest, "invalid pageSize value"))
		}

		pageSizeInt = p
	}

	ctx := c.Context()
	bookings, total, err := b.bookingUseCase.GetAllBookings(ctx, pageInt, pageSizeInt)
	if err != nil {
		b.logger.Error("failed get all bookings", "error", err)
		return generateStatusCodeAndError(c, err)
	}

	b.logger.Info("got all bookings", "bookings", bookings)
	return c.Status(fiber.StatusOK).JSON(dto.GetAllBookingsResponse{
		Bookings: bookings,
		Pagination: dto.Pagination{
			Page:     pageInt,
			PageSize: pageSizeInt,
			Total:    total,
		}})
}
