package entity

import (
	"time"

	"github.com/google/uuid"
)

type Slot struct {
	ID     uuid.UUID `json:"id"`
	RoomID uuid.UUID `json:"room_id"`
	Start  time.Time `json:"start"`
	End    time.Time `json:"end"`
	// добавить поле isActive?
}
