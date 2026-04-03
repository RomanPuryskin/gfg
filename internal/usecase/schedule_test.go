package usecase

import (
	"context"
	"testing"

	"github.com/booking_service/internal/domain/service"
	"github.com/booking_service/internal/usecase/mocks"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestScheduleUsecase_CreateScheduleValidation(t *testing.T) {
	tests := []struct {
		name        string
		roomId      string
		days        []int
		startTime   string
		endTime     string
		expectedErr error
	}{

		{
			name:        "invalid roomId",
			roomId:      "invalid",
			days:        []int{},
			startTime:   "",
			endTime:     "",
			expectedErr: ErrInvalidRoomID,
		},

		{
			name:        "invalid days",
			roomId:      uuid.New().String(),
			days:        []int{0, 1, 2, 9},
			startTime:   "",
			endTime:     "",
			expectedErr: ErrInvalidDays,
		},
		{
			name:        "invalid time format",
			roomId:      uuid.New().String(),
			days:        []int{1, 2, 3},
			startTime:   "trtr",
			endTime:     "14:30",
			expectedErr: ErrInvalidTimeFormat,
		},
		{
			name:        "invalid time interval",
			roomId:      uuid.New().String(),
			days:        []int{1, 2, 3},
			startTime:   "15:20",
			endTime:     "14:30",
			expectedErr: ErrInvalidTimeInterval,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockSchedule := new(mocks.MockScheduleRepository)

			mockTx := &mocks.MockTxRepo{MockScheduleRepo: mockSchedule}
			mockTxManager := &mocks.MockTxManager{TxRepo: mockTx}

			slotGen := service.NewSlotGenerator()

			uc := NewScheduleUseCase(mockTxManager, *slotGen)

			sched, err := uc.CreateSchedule(context.Background(), tt.roomId, tt.days, tt.startTime, tt.endTime)

			assert.ErrorIs(t, err, tt.expectedErr)
			assert.Nil(t, sched)

			mockSchedule.AssertExpectations(t)
		})
	}
}

func TestScheduleUsecase_CreateScheduleRoomNotFound(t *testing.T) {

	roomID := uuid.New()

	mockSchedule := new(mocks.MockScheduleRepository)
	mockRoom := new(mocks.MockRoomRepository)
	mockRoom.
		On("RoomExistsByID", mock.Anything, roomID).
		Return(false, nil)

	mockTx := &mocks.MockTxRepo{
		MockScheduleRepo: mockSchedule,
		MockRoomRepo:     mockRoom,
	}

	mockTxManager := &mocks.MockTxManager{TxRepo: mockTx}

	slotGen := service.NewSlotGenerator()

	uc := NewScheduleUseCase(mockTxManager, *slotGen)

	shed, err := uc.CreateSchedule(context.Background(), roomID.String(), []int{1, 2}, "12:00", "12:30")

	assert.NotNil(t, err)
	assert.ErrorIs(t, err, ErrRoomNotFound)
	assert.Nil(t, shed)

	mockRoom.AssertExpectations(t)
	mockSchedule.AssertNotCalled(t, "ScheduleExistsForRoom", mock.Anything, mock.Anything)
}

func TestScheduleUsecase_CreateScheduleAlreadyExists(t *testing.T) {

	roomID := uuid.New()

	mockSchedule := new(mocks.MockScheduleRepository)
	mockSchedule.
		On("ScheduleExistsForRoom", mock.Anything, roomID).
		Return(true, nil)

	mockRoom := new(mocks.MockRoomRepository)
	mockRoom.
		On("RoomExistsByID", mock.Anything, roomID).
		Return(true, nil)

	mockTx := &mocks.MockTxRepo{
		MockScheduleRepo: mockSchedule,
		MockRoomRepo:     mockRoom,
	}

	mockTxManager := &mocks.MockTxManager{TxRepo: mockTx}

	slotGen := service.NewSlotGenerator()

	uc := NewScheduleUseCase(mockTxManager, *slotGen)

	shed, err := uc.CreateSchedule(context.Background(), roomID.String(), []int{1, 2}, "12:00", "12:30")

	assert.NotNil(t, err)
	assert.ErrorIs(t, err, ErrScheduleAlreadyExists)
	assert.Nil(t, shed)

	mockSchedule.AssertExpectations(t)
	mockRoom.AssertExpectations(t)
	mockSchedule.AssertNotCalled(t, "CreateSchedule", mock.Anything, mock.Anything)
}

func TestScheduleUsecase_CreateScheduleSuccess(t *testing.T) {

	roomID := uuid.New()
	days := []int{1, 2}
	starTime := "12:00"
	endTime := "13:00"
	expectedSlots := 4

	// моки репозиториев
	mockSchedule := new(mocks.MockScheduleRepository)
	mockRoom := new(mocks.MockRoomRepository)
	mockSlot := new(mocks.MockSlotRepository)

	mockTx := &mocks.MockTxRepo{
		MockScheduleRepo: mockSchedule,
		MockRoomRepo:     mockRoom,
		MockSlotRepo:     mockSlot,
	}

	// цепочка вызовов: проверка что комната существует
	mockRoom.
		On("RoomExistsByID", mock.Anything, roomID).
		Return(true, nil)

	// проверка что расписания еще не существует
	mockSchedule.
		On("ScheduleExistsForRoom", mock.Anything, roomID).
		Return(false, nil)

	// создание расписания
	mockSchedule.
		On("CreateSchedule", mock.Anything, mock.AnythingOfType("*entity.Schedule")).
		Return(nil)

	// создание слотов
	mockSlot.On("CreateSlots", mock.Anything, mock.Anything).Return(nil)

	mockTxManager := &mocks.MockTxManager{TxRepo: mockTx}

	slotGen := service.NewSlotGenerator()

	uc := NewScheduleUseCase(mockTxManager, *slotGen)

	shed, err := uc.CreateSchedule(context.Background(), roomID.String(), days, starTime, endTime)
	slots := uc.slotGenerator.GenerateSlotForNDays(shed, 7)

	assert.Nil(t, err)
	assert.NotNil(t, shed)
	assert.Equal(t, roomID, shed.RoomID)
	assert.Equal(t, days, shed.DaysOfWeek)
	assert.Equal(t, starTime, shed.StartTime)
	assert.Equal(t, endTime, shed.EndTime)
	assert.Equal(t, expectedSlots, len(slots))

	mockSchedule.AssertExpectations(t)
	mockRoom.AssertExpectations(t)
	mockSlot.AssertExpectations(t)
}
