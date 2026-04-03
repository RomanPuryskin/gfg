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
	ErrBookingNotFound = errors.New("booking not found")
)

type BookingRepository interface {
	CreateBooking(ctx context.Context, booking *entity.Booking) error
	IsSLotBooked(ctx context.Context, slotId uuid.UUID) (bool, error)
	GetBookingByID(ctx context.Context, bookingId uuid.UUID) (*entity.Booking, error)
	ChangeStatus(ctx context.Context, status string, bookingId uuid.UUID) error
	GetUserBookings(ctx context.Context, userId uuid.UUID) ([]*entity.Booking, error)
	GetAllBookings(ctx context.Context, page, pageSize int) ([]*entity.Booking, int, error)
	SaveLinkToBooking(ctx context.Context, bookingId uuid.UUID, link string) error
}

type bookingRepository struct {
	db querier
}

func NewBookingRepository(db querier) *bookingRepository {
	return &bookingRepository{db: db}
}

func (b *bookingRepository) IsSLotBooked(ctx context.Context, slotId uuid.UUID) (bool, error) {
	var exists bool

	query := `SELECT EXISTS(SELECT 1 FROM booking WHERE slot_id = $1 AND status = 'active')`

	err := b.db.QueryRow(ctx, query, slotId).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("[bookingRepo | IsSLotBooked]: %w", err)
	}

	return exists, nil
}

func (b *bookingRepository) CreateBooking(ctx context.Context, booking *entity.Booking) error {
	query := `INSERT INTO booking (id, slot_id, user_id, status, conference_link, created_at)
			  VALUES($1, $2, $3, $4, $5, $6)`

	_, err := b.db.Exec(ctx, query, booking.ID, booking.SlotID, booking.UserID, booking.Status, booking.ConferenceLink, booking.CreatedAt)
	if err != nil {
		return fmt.Errorf("[bookingRepo | CreateBooking]: %w", err)
	}
	return nil
}

func (b *bookingRepository) GetBookingByID(ctx context.Context, bookingId uuid.UUID) (*entity.Booking, error) {
	var booking entity.Booking

	query := `SELECT id, slot_id, user_id, status, conference_link, created_at
			  from booking
			  WHERE id = $1`

	err := b.db.QueryRow(ctx, query, bookingId).Scan(&booking.ID, &booking.SlotID, &booking.UserID, &booking.Status, &booking.ConferenceLink, &booking.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrBookingNotFound
		}
		return nil, fmt.Errorf("[bookingRepo | GetBookingByID]: %w", err)
	}

	return &booking, nil
}

func (b *bookingRepository) ChangeStatus(ctx context.Context, status string, bookingId uuid.UUID) error {
	query := `UPDATE booking 
			  SET status = $1
			  WHERE id = $2`

	_, err := b.db.Exec(ctx, query, status, bookingId)
	if err != nil {
		return fmt.Errorf("[bookingRepo | ChangeStatus]: %w", err)
	}

	return nil
}

func (b *bookingRepository) GetUserBookings(ctx context.Context, userId uuid.UUID) ([]*entity.Booking, error) {

	query := `SELECT booking.id, slot_id, user_id, status, conference_link, created_at
			  FROM booking
			  JOIN slot ON booking.slot_id = slot.id
			  WHERE booking.user_id = $1 AND slot.start >= $2
			  ORDER BY booking.created_at DESC`

	bookings := make([]*entity.Booking, 0)
	rows, err := b.db.Query(ctx, query, userId, time.Now().UTC())
	if err != nil {
		return nil, fmt.Errorf("[bookingRepo | GetUserBookings]: %w", err)
	}
	for rows.Next() {
		var b entity.Booking

		err := rows.Scan(&b.ID, &b.SlotID, &b.UserID, &b.Status, &b.ConferenceLink, &b.CreatedAt)
		if err != nil {
			return nil, fmt.Errorf("[bookingRepo | GetUserBookings]: %w", err)
		}

		bookings = append(bookings, &b)
	}

	return bookings, nil
}

func (b *bookingRepository) GetAllBookings(ctx context.Context, page, pageSize int) ([]*entity.Booking, int, error) {

	var total int
	query := `SELECT COUNT(*) FROM booking`

	err := b.db.QueryRow(ctx, query).Scan(&total)
	if err != nil {
		return nil, 0, fmt.Errorf("[bookingRepo | GetAllBookings]: %w", err)
	}

	query = `SELECT id, slot_id, user_id, status, conference_link, created_at
			 FROM booking
			 ORDER BY created_at DESC
			 LIMIT $1 OFFSET $2`

	offset := (page - 1) * pageSize
	bookings := make([]*entity.Booking, 0)

	rows, err := b.db.Query(ctx, query, pageSize, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("[bookingRepo | GetAllBookings]: %w", err)
	}

	for rows.Next() {
		var b entity.Booking

		err := rows.Scan(&b.ID, &b.SlotID, &b.UserID, &b.Status, &b.ConferenceLink, &b.CreatedAt)
		if err != nil {
			return nil, 0, fmt.Errorf("[bookingRepo | GetAllBookings]: %w", err)
		}

		bookings = append(bookings, &b)
	}

	return bookings, total, nil
}

func (b *bookingRepository) SaveLinkToBooking(ctx context.Context, bookingId uuid.UUID, link string) error {
	query := `UPDATE booking
			  SET conference_link = $1
			  WHERE id = $2`
	_, err := b.db.Exec(ctx, query, link, bookingId)
	if err != nil {
		return fmt.Errorf("[bookingRepo | SaveLinkToBooking]: %w", err)
	}
	return nil
}
