package mocks

import (
	"context"

	"github.com/stretchr/testify/mock"
)

type MockConferenceService struct {
	mock.Mock
}

// CreateLink - мок реализации метода CreateLink
func (m *MockConferenceService) CreateLink(ctx context.Context, bookingId string) (string, error) {
	args := m.Called(ctx, bookingId)
	return args.String(0), args.Error(1)
}
