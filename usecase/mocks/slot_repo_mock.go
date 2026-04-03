package mocks

import (
	"context"
	"time"

	"github.com/booking_service/internal/domain/entity"
	"github.com/google/uuid"
	"github.com/stretchr/testify/mock"
)

type MockSlotRepository struct {
	mock.Mock
}

func (m *MockSlotRepository) GetSlotByID(ctx context.Context, slotId uuid.UUID) (*entity.Slot, error) {
	args := m.Called(ctx, slotId)
	if r, ok := args.Get(0).(*entity.Slot); ok {
		return r, args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockSlotRepository) CreateSlots(ctx context.Context, slots []*entity.Slot) error {
	args := m.Called(ctx, slots)
	return args.Error(0)
}

func (m *MockSlotRepository) GetSlotsByDate(ctx context.Context, roomId uuid.UUID, date time.Time) ([]*entity.Slot, error) {
	args := m.Called(ctx, roomId, date)
	if r, ok := args.Get(0).([]*entity.Slot); ok {
		return r, args.Error(1)
	}
	return nil, args.Error(1)
}
