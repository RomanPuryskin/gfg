package repository

import (
	"context"
	"fmt"

	"github.com/booking_service/internal/domain/entity"
	"github.com/google/uuid"
)

type RoomRepository interface {
	CreateRoom(ctx context.Context, room *entity.Room) error
	GetAllRooms(ctx context.Context) ([]*entity.Room, error)
	RoomExistsByID(ctx context.Context, id uuid.UUID) (bool, error)
}

type roomRepository struct {
	db querier
}

func NewRoomRepository(db querier) *roomRepository {
	return &roomRepository{db: db}
}

func (r *roomRepository) CreateRoom(ctx context.Context, room *entity.Room) error {
	query := `INSERT INTO room (id, name, description, capacity, created_at)
			  VALUES($1, $2, $3, $4, $5)`

	_, err := r.db.Exec(ctx, query, room.ID, room.Name, room.Description, room.Capacity, room.CreatedAt)
	if err != nil {
		return fmt.Errorf("[roomRepo | CreateRoom]: %w", err)
	}
	return nil
}

func (r *roomRepository) GetAllRooms(ctx context.Context) ([]*entity.Room, error) {
	query := `SELECT id, name, description, capacity, created_at
			  FROM room
			  ORDER BY created_at DESC`

	rooms := make([]*entity.Room, 0)
	rows, err := r.db.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("[roomRepo | GetAllRooms]: %w", err)
	}
	for rows.Next() {
		var room entity.Room

		err := rows.Scan(&room.ID, &room.Name, &room.Description, &room.Capacity, &room.CreatedAt)
		if err != nil {
			return nil, fmt.Errorf("[roomRepo | GetAllRooms]: %w", err)
		}

		rooms = append(rooms, &room)
	}

	return rooms, nil
}

func (r *roomRepository) RoomExistsByID(ctx context.Context, id uuid.UUID) (bool, error) {
	var exists bool

	query := `SELECT EXISTS(SELECT 1 FROM room WHERE id = $1)`

	err := r.db.QueryRow(ctx, query, id).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("[roomRepo | RoomExistsByID]: %w", err)
	}

	return exists, nil
}
