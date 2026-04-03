package entity

import (
	"time"

	"github.com/google/uuid"
)

type BookingStatus string

const (
	BookingStatusActive   BookingStatus = "active"
	BookingStatusCanceled BookingStatus = "cancelled"
)

type Booking struct {
	ID             uuid.UUID     `json:"id"`
	SlotID         uuid.UUID     `json:"slot_id"`
	UserID         uuid.UUID     `json:"user_id"`
	Status         BookingStatus `json:"status"`
	ConferenceLink *string       `json:"conference_link"`
	CreatedAt      time.Time     `json:"created_at"`
}
