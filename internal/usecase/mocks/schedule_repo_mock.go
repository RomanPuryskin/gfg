package mocks

import (
	"context"

	"github.com/booking_service/internal/domain/entity"
	"github.com/google/uuid"
	"github.com/stretchr/testify/mock"
)

type MockScheduleRepository struct {
	mock.Mock
}

func (m *MockScheduleRepository) CreateSchedule(ctx context.Context, schedule *entity.Schedule) error {
	args := m.Called(ctx, schedule)
	return args.Error(0)
}

func (m *MockScheduleRepository) ScheduleExistsForRoom(ctx context.Context, roomID uuid.UUID) (bool, error) {
	args := m.Called(ctx, roomID)
	return args.Bool(0), args.Error(1)
}

func (m *MockScheduleRepository) GetScheduleForRoom(ctx context.Context, roomID uuid.UUID) (*entity.Schedule, error) {
	args := m.Called(ctx, roomID)
	if r, ok := args.Get(0).(*entity.Schedule); ok {
		return r, args.Error(1)
	}
	return nil, args.Error(1)
}
