package usecase

import (
	"context"
	"errors"
	"fmt"

	"github.com/booking_service/internal/domain/entity"
	"github.com/booking_service/internal/domain/service"
	"github.com/booking_service/internal/repository"
	"github.com/google/uuid"
)

var (
	ErrInvalidRoomID         = errors.New("invalid roomID")
	ErrInvalidDays           = errors.New("invalid days")
	ErrInvalidTimeFormat     = errors.New("invalid time format")
	ErrInvalidTimeInterval   = errors.New("invalid time interval")
	ErrRoomNotFound          = errors.New("room not found")
	ErrScheduleAlreadyExists = errors.New("schedule already exists")
)

type ScheduleUseCase interface {
	CreateSchedule(ctx context.Context, roomID string, days []int, startTime, endTime string) (*entity.Schedule, error)
}

type scheduleUseCase struct {
	txManager     repository.TxManager
	slotGenerator service.SlotGenerator
}

func NewScheduleUseCase(txManager repository.TxManager, sg service.SlotGenerator) *scheduleUseCase {
	return &scheduleUseCase{
		txManager:     txManager,
		slotGenerator: sg,
	}
}

func (s *scheduleUseCase) CreateSchedule(ctx context.Context, roomID string, days []int, startTime, endTime string) (*entity.Schedule, error) {

	// проверим roomId на валидность формата uuid
	UUIDroomID, err := uuid.Parse(roomID)
	if err != nil {
		return nil, ErrInvalidRoomID
	}

	// проверим валидность days
	if !entity.IsValidWeekDays(days) {
		return nil, ErrInvalidDays
	}

	// проверим время начала и конца на корректность
	validStart, err := entity.IsValidTime(startTime)
	if err != nil {
		return nil, fmt.Errorf("[schedule useCase | CreateSchedule]: %w", err)
	}
	validEnd, err := entity.IsValidTime(endTime)
	if err != nil {
		return nil, fmt.Errorf("[schedule useCase | CreateSchedule]: %w", err)
	}

	if !validStart || !validEnd {
		return nil, ErrInvalidTimeFormat
	}

	// проверим на корректность временного интервала
	if !entity.IsValidTimeInterval(startTime, endTime) {
		return nil, ErrInvalidTimeInterval
	}

	var schedule entity.Schedule
	err = s.txManager.WithTx(ctx, func(tx repository.TxRepository) error {

		// проверим что room с таким roomId существует
		exists, err := tx.Rooms().RoomExistsByID(ctx, UUIDroomID)
		if err != nil {
			return fmt.Errorf("[schedule useCase | CreateSchedule]: %w", err)
		}
		if !exists {
			return ErrRoomNotFound
		}

		// проверим, есть ли уже расписание для комнаты
		exists, err = tx.Schedules().ScheduleExistsForRoom(ctx, UUIDroomID)
		if err != nil {
			return fmt.Errorf("[schedule useCase | CreateSchedule]: %w", err)
		}
		if exists {
			return ErrScheduleAlreadyExists
		}

		// создание schedule
		shed := entity.Schedule{
			ID:         uuid.New(),
			RoomID:     UUIDroomID,
			DaysOfWeek: days,
			StartTime:  startTime,
			EndTime:    endTime,
		}

		err = tx.Schedules().CreateSchedule(ctx, &shed)
		if err != nil {
			return fmt.Errorf("[schedule useCase | CreateSchedule]: %w", err)
		}

		// создадим слоты

		// создадим slot generator в http -> domain -> slotGenerator. Здесь прокинем его в зависимость. Передадим его schedule
		// он создаст массив slots, мы его тут получим и тут вызовем метод для вставки слотов из slotRepo

		//сгенерируем слоты на неделю
		slots := s.slotGenerator.GenerateSlotForNDays(&shed, 7)

		err = tx.Slots().CreateSlots(ctx, slots)
		if err != nil {
			return fmt.Errorf("[schedule useCase | CreateSchedule]: %w", err)
		}

		schedule = shed

		return nil
	})

	if err != nil {
		return nil, err
	}
	return &schedule, nil
}
