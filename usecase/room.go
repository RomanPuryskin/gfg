package usecase

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/booking_service/internal/domain/entity"
	"github.com/booking_service/internal/repository"
	"github.com/google/uuid"
)

var (
	ErrRoomNameRequired = errors.New("room name is required")
)

type RoomUseCase interface {
	CreateRoom(ctx context.Context, name string, description *string, capacity *int) (*entity.Room, error)
	GetRoomList(ctx context.Context) ([]*entity.Room, error)
}

type roomUseCase struct {
	txManager repository.TxManager
}

func NewRoomUseCase(txManager repository.TxManager) *roomUseCase {
	return &roomUseCase{
		txManager: txManager,
	}
}

func (r *roomUseCase) CreateRoom(ctx context.Context, name string, description *string, capacity *int) (*entity.Room, error) {
	if name == "" {
		return nil, ErrRoomNameRequired
	}

	var roomResp entity.Room

	err := r.txManager.WithTx(ctx, func(tx repository.TxRepository) error {
		room := &entity.Room{
			ID:          uuid.New(),
			Name:        name,
			Description: description,
			Capacity:    capacity,
			CreatedAt:   time.Now().UTC(),
		}

		err := tx.Rooms().CreateRoom(ctx, room)
		if err != nil {
			return fmt.Errorf("[room useCase | CreateRoom]: %w", err)
		}

		roomResp = *room
		return nil
	})
	if err != nil {
		return nil, err
	}

	return &roomResp, nil
}

func (r *roomUseCase) GetRoomList(ctx context.Context) ([]*entity.Room, error) {

	var rooms []*entity.Room

	err := r.txManager.WithTx(ctx, func(tx repository.TxRepository) error {
		var err error
		rooms, err = tx.Rooms().GetAllRooms(ctx)
		if err != nil {
			return fmt.Errorf("[room useCase | GetRoomList]: %w", err)
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	return rooms, nil
}
