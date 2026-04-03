package usecase

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/booking_service/internal/domain/entity"
	"github.com/booking_service/internal/domain/service"
	"github.com/booking_service/internal/repository"
	"github.com/google/uuid"
)

var (
	ErrInvalidDateFormat = errors.New("invalid date format")
)

type SlotUseCase interface {
	GetAvaliableSlots(ctx context.Context, roomId, dateStr string) ([]*entity.Slot, error)
}

type slotUseCase struct {
	txManager     repository.TxManager
	slotGenerator service.SlotGenerator
}

func NewSlotUseCase(txManager repository.TxManager, slotGenerator service.SlotGenerator) *slotUseCase {
	return &slotUseCase{
		txManager:     txManager,
		slotGenerator: slotGenerator,
	}
}

func (s *slotUseCase) GetAvaliableSlots(ctx context.Context, roomId, dateStr string) ([]*entity.Slot, error) {
	// распарсим roomId
	UUIDRoomID, err := uuid.Parse(roomId)
	if err != nil {
		return nil, ErrInvalidRoomID
	}

	date, err := time.Parse("2006-01-02", dateStr)
	if err != nil {
		return nil, ErrInvalidDateFormat
	}
	date = date.UTC()

	var slotsRes []*entity.Slot
	err = s.txManager.WithTx(ctx, func(tx repository.TxRepository) error {
		// проверим, существует ли комната
		exists, err := tx.Rooms().RoomExistsByID(ctx, UUIDRoomID)
		if err != nil {
			return fmt.Errorf("[slot useCase | GetAvaliableSlots]: %w", err)
		}
		if !exists {
			return ErrRoomNotFound
		}

		// получим расписание комнаты
		schedule, err := tx.Schedules().GetScheduleForRoom(ctx, UUIDRoomID)
		if err != nil {
			if err != repository.ErrScheduleNotFound {
				return fmt.Errorf("[slot useCase | GetAvaliableSlots]: %w", err)
			}
		}

		// текущее время
		now := time.Now().UTC()

		// если укладываемся в окно 7 дней, то возьмем из БД
		limit := time.Date(now.Year(), now.Month(), now.Day()+7, 0, 0, 0, 0, time.UTC)
		// берем из БД
		if date.Before(limit) {
			// если выбираем на сегодняшний день, то нужно учесть минуты и часы чтобы показать только будущие слоты
			if time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC).Equal(date) {
				slots, err := tx.Slots().GetSlotsByDate(ctx, UUIDRoomID, now)
				if err != nil {
					return fmt.Errorf("[slot useCase | GetAvaliableSlots]: %w", err)
				}
				slotsRes = slots
			} else {
				slots, err := tx.Slots().GetSlotsByDate(ctx, UUIDRoomID, date)
				if err != nil {
					return fmt.Errorf("[slot useCase | GetAvaliableSlots]: %w", err)
				}
				slotsRes = slots
			}

		} else {
			// сгенерируем слоты по требованию
			generatedSlots := s.slotGenerator.GenerateSlotsForOneDate(schedule, date)

			// сохраним их в БД
			err := tx.Slots().CreateSlots(ctx, generatedSlots)
			if err != nil {
				return fmt.Errorf("[slot useCase | GetAvaliableSlots]: %w", err)
			}

			slotsRes = generatedSlots
		}

		return nil
	})

	if err != nil {
		return nil, err
	}
	return slotsRes, nil
}
