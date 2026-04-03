package dto

import "github.com/booking_service/internal/domain/entity"

type CreateRoomRequest struct {
	Name        string  `json:"name"`
	Description *string `json:"description"`
	Capacity    *int    `json:"capacity"`
}

type CreateRoomResponse struct {
	Room entity.Room `json:"room"`
}

type ListRoomsResponse struct {
	Rooms []*entity.Room `json:"rooms"`
}
