package mocks

import (
	"context"

	"github.com/booking_service/internal/domain/entity"
	"github.com/google/uuid"
	"github.com/stretchr/testify/mock"
)

type MockRoomRepository struct {
	mock.Mock
}

func (m *MockRoomRepository) CreateRoom(ctx context.Context, room *entity.Room) error {
	args := m.Called(ctx, room)
	return args.Error(0)
}

func (m *MockRoomRepository) GetAllRooms(ctx context.Context) ([]*entity.Room, error) {
	args := m.Called(ctx)
	if r, ok := args.Get(0).([]*entity.Room); ok {
		return r, args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockRoomRepository) RoomExistsByID(ctx context.Context, id uuid.UUID) (bool, error) {
	args := m.Called(ctx, id)
	return args.Bool(0), args.Error(1)
}
