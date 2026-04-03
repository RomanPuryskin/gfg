package service

import (
	"time"

	"github.com/booking_service/internal/domain/entity"
	"github.com/booking_service/pkg/utils"
	"github.com/google/uuid"
)

const slotDuration = 30 * time.Minute

type SlotGenerator struct {
}

func NewSlotGenerator() *SlotGenerator {
	return &SlotGenerator{}
}

func (s *SlotGenerator) GenerateSlotForNDays(schedule *entity.Schedule, daysCount int) []*entity.Slot {
	now := time.Now().UTC()
	nowDateYMD := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)

	slots := make([]*entity.Slot, 0)

	for i := 0; i < daysCount; i++ {
		date := nowDateYMD.AddDate(0, 0, i)
		daySlots := s.GenerateSlotsForOneDate(schedule, date)
		slots = append(slots, daySlots...)
	}

	return slots
}

func (s *SlotGenerator) GenerateSlotsForOneDate(schedue *entity.Schedule, date time.Time) []*entity.Slot {

	weekday := int(date.Weekday())
	// если это воскресенье
	if weekday == 0 {
		weekday = 7
	}

	// проверим, есть ли этот день в расписании комнаты
	exists := false
	for _, day := range schedue.DaysOfWeek {
		if day == weekday {
			exists = true
			break
		}
	}
	if !exists {
		return []*entity.Slot{}
	}

	startOfSchedule := utils.ValidHHMMToTime(schedue.StartTime)
	endOfSchedule := utils.ValidHHMMToTime(schedue.EndTime)

	slots := make([]*entity.Slot, 0)

	// используем для начала каждого слота
	startCurrentSlot := time.Date(date.Year(), date.Month(), date.Day(),
		startOfSchedule.Hour(), startOfSchedule.Minute(), 0, 0, time.UTC)

	// окончание доступного расписания на день
	endOfDay := time.Date(date.Year(), date.Month(), date.Day(),
		endOfSchedule.Hour(), endOfSchedule.Minute(), 0, 0, time.UTC)

	// текущую дату будем использовать для того, чтобы пропустить слоты, которые доступны по расписанию, но мы
	// создали расписание позже в течение дня и они уже в прошлом только в этот день
	now := time.Now().UTC()
	nowDateYMD := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)

	// нарезаем слоты по 30 минут
	for {

		endCurrentSlot := startCurrentSlot.Add(slotDuration)

		if endCurrentSlot.After(endOfDay) {
			break
		}

		// нужно пропустить слоты, которые могут быть по расписанию на сегодняшний день, но они остались в прошлом потому
		// что мы создали расписание в течение дня ( только для текущего )
		if date.Equal(nowDateYMD) {
			if startCurrentSlot.Before(now) {
				startCurrentSlot = endCurrentSlot
				continue
			}
		}

		slots = append(slots, &entity.Slot{
			ID:     uuid.New(),
			RoomID: schedue.RoomID,
			Start:  startCurrentSlot,
			End:    endCurrentSlot,
		})

		startCurrentSlot = endCurrentSlot
	}

	return slots
}
