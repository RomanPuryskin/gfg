package service

import (
	"context"
)

type ConferenceService interface {
	CreateLink(ctx context.Context, bookingId string) (string, error)
}
