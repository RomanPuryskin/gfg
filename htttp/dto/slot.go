package dto

import "github.com/booking_service/internal/domain/entity"

type GetAvaliableSlotsResponse struct {
	Slots []*entity.Slot `json:"slots"`
}
