package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/booking_service/internal/domain/entity"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

var (
	ErrSlotNotFound = errors.New("slot not found")
)

type SlotRepository interface {
	GetSlotByID(ctx context.Context, slotId uuid.UUID) (*entity.Slot, error)
	CreateSlots(ctx context.Context, slots []*entity.Slot) error
	GetSlotsByDate(ctx context.Context, roomId uuid.UUID, date time.Time) ([]*entity.Slot, error)
}

type slotRepository struct {
	db querier
}

func NewSlotRepository(db querier) *slotRepository {
	return &slotRepository{db: db}
}

func (s *slotRepository) GetSlotByID(ctx context.Context, slotId uuid.UUID) (*entity.Slot, error) {
	var slot entity.Slot

	query := `SELECT id, room_id, "start", "end"
			  FROM slot
			  WHERE id = $1`

	err := s.db.QueryRow(ctx, query, slotId).Scan(&slot.ID, &slot.RoomID, &slot.Start, &slot.End)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrSlotNotFound
		}
		return nil, fmt.Errorf("[slotRepo | GetSlotByID]: %w", err)
	}

	return &slot, nil
}

func (s *slotRepository) CreateSlots(ctx context.Context, slots []*entity.Slot) error {

	query := `
		INSERT INTO slot (id, room_id, "start", "end")
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (room_id, "start") DO NOTHING
	`

	for _, slot := range slots {
		_, err := s.db.Exec(ctx, query, slot.ID, slot.RoomID, slot.Start, slot.End)
		if err != nil {
			return fmt.Errorf("[slotRepo | CreateSlots]: %w", err)
		}
	}

	return nil
}

func (s *slotRepository) GetSlotsByDate(ctx context.Context, roomId uuid.UUID, date time.Time) ([]*entity.Slot, error) {
	slots := make([]*entity.Slot, 0)
	query := `SELECT s.id, s.room_id, s."start", s."end"
			  FROM slot s
			  WHERE s.room_id = $1
  				AND s."start" >= $2
  				AND s."start" < $3
  				AND NOT EXISTS (
    				SELECT 1
    				FROM booking b
    				WHERE b.slot_id = s.id
      				AND b.status = 'active'
  				)
		  	  ORDER BY s."start";`

	rows, err := s.db.Query(ctx, query, roomId,
		date,
		time.Date(date.Year(), date.Month(), date.Day()+1, 0, 0, 0, 0, time.UTC))
	if err != nil {
		return nil, fmt.Errorf("[slotRepo | GetSlotsByDate]: %w", err)
	}

	for rows.Next() {
		var slot entity.Slot

		err := rows.Scan(&slot.ID, &slot.RoomID, &slot.Start, &slot.End)
		if err != nil {
			return nil, fmt.Errorf("[slotRepo | GetSlotsByDate]: %w", err)
		}

		slots = append(slots, &slot)
	}
	return slots, nil
}
