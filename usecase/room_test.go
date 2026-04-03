package usecase

import (
	"context"
	"testing"

	"github.com/booking_service/internal/domain/entity"
	"github.com/booking_service/internal/usecase/mocks"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestRoomUsecase_CreateRoom(t *testing.T) {
	tests := []struct {
		name        string
		roomName    string
		description *string
		capacity    *int
		setupMocks  func(*mocks.MockRoomRepository)
		expectedErr error
	}{
		{
			name:        "empty name",
			roomName:    "",
			setupMocks:  func(m *mocks.MockRoomRepository) {},
			expectedErr: ErrRoomNameRequired,
		},
		{
			name:     "success room created",
			roomName: "testname",
			description: func() *string {
				s := "testdescription"
				return &s
			}(),
			capacity: func() *int {
				c := 1
				return &c
			}(),
			setupMocks: func(m *mocks.MockRoomRepository) {
				m.On("CreateRoom", mock.Anything, mock.AnythingOfType("*entity.Room")).Return(nil)
			},
			expectedErr: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRoom := new(mocks.MockRoomRepository)
			if tt.setupMocks != nil {
				tt.setupMocks(mockRoom)
			}
			mockTx := &mocks.MockTxRepo{MockRoomRepo: mockRoom}
			mockTxManager := &mocks.MockTxManager{TxRepo: mockTx}

			uc := NewRoomUseCase(mockTxManager)

			room, err := uc.CreateRoom(context.Background(), tt.roomName, tt.description, tt.capacity)

			if tt.expectedErr != nil {
				assert.ErrorIs(t, err, tt.expectedErr)
				assert.Nil(t, room)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, room)
				assert.Equal(t, tt.roomName, room.Name)
				assert.Equal(t, *tt.description, *room.Description)
				assert.Equal(t, *tt.capacity, *room.Capacity)
			}

			mockRoom.AssertExpectations(t)
		})
	}
}

func TestRoomUsecase_GetRoomList(t *testing.T) {
	tests := []struct {
		name          string
		setupMocks    func(*mocks.MockRoomRepository)
		expectedErr   error
		expectedCount int
	}{
		{
			name: "empty list",
			setupMocks: func(m *mocks.MockRoomRepository) {
				m.On("GetAllRooms", mock.Anything).Return([]*entity.Room{}, nil)
			},
			expectedErr:   nil,
			expectedCount: 0,
		},
		{
			name: "success get rooms list",
			setupMocks: func(m *mocks.MockRoomRepository) {
				rooms := []*entity.Room{
					{ID: uuid.New(), Name: "1"},
					{ID: uuid.New(), Name: "2"},
					{ID: uuid.New(), Name: "3"},
					{ID: uuid.New(), Name: "4"},
					{ID: uuid.New(), Name: "5"},
					{ID: uuid.New(), Name: "6"},
				}
				m.On("GetAllRooms", mock.Anything).Return(rooms, nil)
			},
			expectedErr:   nil,
			expectedCount: 6,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRoom := new(mocks.MockRoomRepository)
			if tt.setupMocks != nil {
				tt.setupMocks(mockRoom)
			}
			mockTx := &mocks.MockTxRepo{MockRoomRepo: mockRoom}
			mockTxManager := &mocks.MockTxManager{TxRepo: mockTx}

			uc := NewRoomUseCase(mockTxManager)

			rooms, err := uc.GetRoomList(context.Background())

			if tt.expectedErr != nil {
				assert.ErrorIs(t, err, tt.expectedErr)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, rooms)
				assert.Equal(t, tt.expectedCount, len(rooms))
			}

			mockRoom.AssertExpectations(t)
		})
	}
}
