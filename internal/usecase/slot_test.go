package usecase

import (
	"context"
	"testing"
	"time"

	"github.com/booking_service/internal/domain/entity"
	"github.com/booking_service/internal/domain/service"
	"github.com/booking_service/internal/usecase/mocks"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestSlotUsecase_GetAvaliableSlotsValidation(t *testing.T) {
	tests := []struct {
		name        string
		roomId      string
		dateStr     string
		expectedErr error
	}{

		{
			name:        "invalid roomId",
			roomId:      "invalid",
			dateStr:     "2026-04-03",
			expectedErr: ErrInvalidRoomID,
		},

		{
			name:        "invalid date format",
			roomId:      uuid.New().String(),
			dateStr:     "2026-0403",
			expectedErr: ErrInvalidDateFormat,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockSlot := new(mocks.MockSlotRepository)

			mockTx := &mocks.MockTxRepo{MockSlotRepo: mockSlot}
			mockTxManager := &mocks.MockTxManager{TxRepo: mockTx}

			slotGen := service.NewSlotGenerator()

			uc := NewSlotUseCase(mockTxManager, *slotGen)

			slots, err := uc.GetAvaliableSlots(context.Background(), tt.roomId, tt.dateStr)

			assert.NotNil(t, err)
			assert.ErrorIs(t, err, tt.expectedErr)
			assert.Nil(t, slots)

			mockSlot.AssertExpectations(t)
		})
	}
}

func TestScheduleUsecase_GetAvaliableSlotsRoomNotFound(t *testing.T) {

	roomId := uuid.New()
	dateStr := "2026-04-03"

	mockSlot := new(mocks.MockSlotRepository)
	mockRoom := new(mocks.MockRoomRepository)
	mockRoom.
		On("RoomExistsByID", mock.Anything, roomId).
		Return(false, nil)

	mockTx := &mocks.MockTxRepo{
		MockSlotRepo: mockSlot,
		MockRoomRepo: mockRoom,
	}

	mockTxManager := &mocks.MockTxManager{TxRepo: mockTx}

	slotGen := service.NewSlotGenerator()

	uc := NewSlotUseCase(mockTxManager, *slotGen)

	slots, err := uc.GetAvaliableSlots(context.Background(), roomId.String(), dateStr)

	assert.NotNil(t, err)
	assert.ErrorIs(t, err, ErrRoomNotFound)
	assert.Nil(t, slots)

	mockSlot.AssertExpectations(t)
	mockRoom.AssertExpectations(t)
}

// тест для получения слотов на срок не более 7 дней
func TestScheduleUsecase_GetAvaliableSlotsIn7Days(t *testing.T) {

	roomID := uuid.New()
	now := time.Now()
	tomorrow := time.Date(now.Year(), now.Month(), now.Day()+1, 0, 0, 0, 0, time.UTC)
	DaysOfWeek := []int{1, 2, 3, 4, 5, 6, 7}
	StartTime := "12:00"
	EndTime := "13:00"

	mockRoom := new(mocks.MockRoomRepository)
	mockSched := new(mocks.MockScheduleRepository)
	mockSlot := new(mocks.MockSlotRepository)

	mockTx := &mocks.MockTxRepo{
		MockSlotRepo:     mockSlot,
		MockRoomRepo:     mockRoom,
		MockScheduleRepo: mockSched,
	}

	mockRoom.
		On("RoomExistsByID", mock.Anything, roomID).
		Return(true, nil)

	mockSched.
		On("GetScheduleForRoom", mock.Anything, roomID).
		Return(&entity.Schedule{
			ID:         uuid.New(),
			RoomID:     roomID,
			DaysOfWeek: DaysOfWeek,
			StartTime:  StartTime,
			EndTime:    EndTime,
		}, nil)

	expectedSlots := []*entity.Slot{
		{
			ID:     uuid.Nil,
			RoomID: roomID,
			Start:  time.Date(tomorrow.Year(), tomorrow.Month(), tomorrow.Day(), 12, 0, 0, 0, time.UTC),
			End:    time.Date(tomorrow.Year(), tomorrow.Month(), tomorrow.Day(), 12, 30, 0, 0, time.UTC),
		},
		{
			ID:     uuid.Nil,
			RoomID: roomID,
			Start:  time.Date(tomorrow.Year(), tomorrow.Month(), tomorrow.Day(), 12, 30, 0, 0, time.UTC),
			End:    time.Date(tomorrow.Year(), tomorrow.Month(), tomorrow.Day(), 13, 0, 0, 0, time.UTC),
		},
	}
	mockSlot.
		On("GetSlotsByDate", mock.Anything, roomID, tomorrow).
		Return(expectedSlots, nil)

	mockTxManager := &mocks.MockTxManager{TxRepo: mockTx}

	slotGen := service.NewSlotGenerator()

	uc := NewSlotUseCase(mockTxManager, *slotGen)

	slots, err := uc.GetAvaliableSlots(context.Background(), roomID.String(), tomorrow.Format("2006-01-02"))

	assert.Nil(t, err)
	assert.NotNil(t, slots)
	assert.Equal(t, slots, expectedSlots)

	mockSlot.AssertExpectations(t)
	mockRoom.AssertExpectations(t)
	mockSched.AssertExpectations(t)
}

func TestScheduleUsecase_GetAvaliableSlotsNotIn7Days(t *testing.T) {

	roomID := uuid.New()
	now := time.Now()
	nextWeek := time.Date(now.Year(), now.Month(), now.Day()+9, 0, 0, 0, 0, time.UTC)
	DaysOfWeek := []int{1, 2, 3, 4, 5, 6, 7}
	StartTime := "12:00"
	EndTime := "13:00"

	mockRoom := new(mocks.MockRoomRepository)
	mockSched := new(mocks.MockScheduleRepository)
	mockSlot := new(mocks.MockSlotRepository)

	slotGen := service.NewSlotGenerator()

	mockTx := &mocks.MockTxRepo{
		MockSlotRepo:     mockSlot,
		MockRoomRepo:     mockRoom,
		MockScheduleRepo: mockSched,
	}

	mockRoom.
		On("RoomExistsByID", mock.Anything, roomID).
		Return(true, nil)

	mockSched.
		On("GetScheduleForRoom", mock.Anything, roomID).
		Return(&entity.Schedule{
			ID:         uuid.New(),
			RoomID:     roomID,
			DaysOfWeek: DaysOfWeek,
			StartTime:  StartTime,
			EndTime:    EndTime,
		}, nil)

	mockSlot.
		On("CreateSlots", mock.Anything, mock.MatchedBy(func(slots []*entity.Slot) bool {
			if len(slots) != 2 {
				return false
			}
			s1 := slots[0]
			s2 := slots[1]
			if s1.Start.Day() != nextWeek.Day() {
				return false
			}

			if s1.Start.Hour() != 12 || s1.End.Minute() != 30 {
				return false
			}

			if s2.Start.Minute() != 30 || s2.End.Hour() != 13 {
				return false
			}

			if s1.RoomID != roomID || s2.RoomID != roomID {
				return false
			}

			return true
		})).
		Return(nil)

	mockTxManager := &mocks.MockTxManager{TxRepo: mockTx}

	uc := NewSlotUseCase(mockTxManager, *slotGen)

	slots, err := uc.GetAvaliableSlots(context.Background(), roomID.String(), nextWeek.Format("2006-01-02"))

	assert.Nil(t, err)
	assert.NotNil(t, slots)
	assert.Len(t, slots, 2)

	assert.Equal(t, roomID, slots[0].RoomID)
	assert.Equal(t, 12, slots[0].Start.Hour())
	assert.Equal(t, 30, slots[0].End.Minute())

	mockSlot.AssertExpectations(t)
	mockRoom.AssertExpectations(t)
	mockSched.AssertExpectations(t)
}
