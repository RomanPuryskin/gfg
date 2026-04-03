package repository

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type TxRepository interface {
	Users() UserRepository
	Rooms() RoomRepository
	Schedules() ScheduleRepository
	Slots() SlotRepository
	Bookings() BookingRepository

	Commit(ctx context.Context) error
	Rollback(ctx context.Context) error
}

type txRepository struct {
	tx           pgx.Tx
	userRepo     UserRepository
	roomRepo     RoomRepository
	scheduleRepo ScheduleRepository
	slotRepo     SlotRepository
	bookingRepo  BookingRepository
}

func (t *txRepository) Users() UserRepository {
	return t.userRepo
}

func (t *txRepository) Rooms() RoomRepository {
	return t.roomRepo
}

func (t *txRepository) Schedules() ScheduleRepository {
	return t.scheduleRepo
}

func (t *txRepository) Slots() SlotRepository {
	return t.slotRepo
}

func (t *txRepository) Bookings() BookingRepository {
	return t.bookingRepo
}

func (t *txRepository) Commit(ctx context.Context) error {
	return t.tx.Commit(ctx)
}

func (t *txRepository) Rollback(ctx context.Context) error {
	return t.tx.Rollback(ctx)
}

type TxManager interface {
	WithTx(ctx context.Context, fn func(TxRepository) error) error
}

type txManager struct {
	db *pgxpool.Pool
}

func NewTxManager(db *pgxpool.Pool) *txManager {
	return &txManager{db: db}
}

func (m *txManager) WithTx(ctx context.Context, fn func(TxRepository) error) error {
	tx, err := m.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("[transactionRepo | begin transaction]: %w", err)
	}

	txRepo := &txRepository{
		tx:           tx,
		userRepo:     NewUserRepository(tx),
		roomRepo:     NewRoomRepository(tx),
		scheduleRepo: NewScheduleRepository(tx),
		slotRepo:     NewSlotRepository(tx),
		bookingRepo:  NewBookingRepository(tx),
	}

	if err := fn(txRepo); err != nil {
		if err := tx.Rollback(ctx); err != nil {
			return fmt.Errorf("[transactionRepo | rollback transaction]: %w", err)
		}

		return fmt.Errorf("[transactionRepo]: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("[transactionRepo | commit transaction]: %w", err)
	}

	return nil
}

type querier interface {
	Exec(ctx context.Context, sql string, arguments ...any) (pgconn.CommandTag, error)
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}
