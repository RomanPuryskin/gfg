package dto

import "github.com/booking_service/internal/domain/entity"

type CreateBookingRequest struct {
	SlotID               string `json:"slotId"`
	CreateCOnferenceLink bool   `json:"createConferenceLink"`
}

type CreateBookingResponse struct {
	Booking entity.Booking `json:"booking"`
}

type UserBookingsResponse struct {
	Bookings []*entity.Booking `json:"bookings"`
}

type GetAllBookingsResponse struct {
	Bookings   []*entity.Booking `json:"bookings"`
	Pagination Pagination        `json:"pagination"`
}
