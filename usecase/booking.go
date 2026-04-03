package usecase

import (
	"context"
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/booking_service/internal/domain/entity"
	"github.com/booking_service/internal/domain/service"
	"github.com/booking_service/internal/repository"
	"github.com/google/uuid"
)

var (
	ErrInvalidUserID      = errors.New("invalid userID")
	ErrInvalidSlotID      = errors.New("invalid slotID")
	ErrInvalidBookingID   = errors.New("invalid bookingID")
	ErrSlotNotFound       = errors.New("slot not found")
	ErrBookingNotFound    = errors.New("booking not found")
	ErrSlotExpired        = errors.New("slot expired")
	ErrSlotBooked         = errors.New("slot booked")
	ErrAnotherUserBooking = errors.New("another user's booking")
)

type BookingUseCase interface {
	CreateBooking(ctx context.Context, userId, slotId string, createLink bool) (*entity.Booking, error)
	CancelBooking(ctx context.Context, bookingId, userId string) (*entity.Booking, error)
	GetUserBookings(ctx context.Context, userId string) ([]*entity.Booking, error)
	GetAllBookings(ctx context.Context, page, pageSize int) ([]*entity.Booking, int, error)
}

type bookingUseCase struct {
	txManager repository.TxManager
	confServ  service.ConferenceService
}

func NewBookingUseCase(txManager repository.TxManager, confServ service.ConferenceService) *bookingUseCase {
	return &bookingUseCase{
		txManager: txManager,
		confServ:  confServ,
	}
}

func (b *bookingUseCase) CreateBooking(ctx context.Context, userId, slotId string, createLink bool) (*entity.Booking, error) {
	// проверим на корректность userID и SlotID
	UUIDUserID, err := uuid.Parse(userId)
	if err != nil {
		return nil, ErrInvalidUserID
	}
	UUIDSlotID, err := uuid.Parse(slotId)
	if err != nil {
		return nil, ErrInvalidSlotID
	}

	var bookingRes entity.Booking

	err = b.txManager.WithTx(ctx, func(tx repository.TxRepository) error {
		// получим слот по id
		slot, err := tx.Slots().GetSlotByID(ctx, UUIDSlotID)
		if err != nil {
			if errors.Is(err, repository.ErrSlotNotFound) {
				return ErrSlotNotFound
			}

			return fmt.Errorf("[booking useCase | CreateBooking]: %w", err)
		}

		// проверим, не старый ли слот
		if slot.Start.Before(time.Now()) {
			return ErrSlotExpired
		}

		// проверим, доуступен ли слот для бронирования
		isBooked, err := tx.Bookings().IsSLotBooked(ctx, UUIDSlotID)
		if err != nil {
			return fmt.Errorf("[booking useCase | CreateBooking]: %w", err)
		}

		if isBooked {
			return ErrSlotBooked
		}

		// создадим conference link
		var link *string

		// обращаемся к внешнему сервису
		// если получаем ошибку, запускаем горутину с retry и запускаем команду update link у booking
		// если ошибки нет, сразу создаем booking

		booking := &entity.Booking{
			ID:             uuid.New(),
			SlotID:         UUIDSlotID,
			UserID:         UUIDUserID,
			Status:         "active",
			ConferenceLink: link,
			CreatedAt:      time.Now().UTC(),
		}

		err = tx.Bookings().CreateBooking(ctx, booking)
		if err != nil {
			return fmt.Errorf("[booking useCase | CreateBooking]: %w", err)
		}

		bookingRes = *booking

		return nil
	})

	if err != nil {
		return nil, err
	}

	if createLink {
		// подождем пока запись о брони точно сохранится в БД
		time.Sleep(200 * time.Millisecond)
		go func() {
			ctxForService, cancel := context.WithTimeout(ctx, 1*time.Second)
			defer cancel()

			// реализуем retry
			for i := 0; i < 3; i++ {

				// проверим, не завершился ли контекст перед запуском очередной попытки
				select {
				case <-ctx.Done():
					return
				default:
				}

				link, err := b.confServ.CreateLink(ctxForService, bookingRes.ID.String())

				// проверим, не завершился ли контекст после запуска очередной попытки
				select {
				case <-ctx.Done():
					return
				default:
				}

				log.Printf("try %v to create link on bookingId: %s ", i+1, bookingRes.ID.String())
				if err != nil {
					log.Printf("error: %s\n", err.Error())
					time.Sleep(1 * time.Second)
					continue
				}

				// сохраним ссылку с соответствующей бронью
				err = b.txManager.WithTx(ctx, func(tx repository.TxRepository) error {
					err := tx.Bookings().SaveLinkToBooking(ctx, bookingRes.ID, link)
					if err != nil {
						return fmt.Errorf("[booking useCase | CreateBooking | save link]: %w", err)
					}
					return nil
				})
				if err != nil {
					log.Println(err)
				}

				log.Printf("link created:%s bookingId: %s\n", link, bookingRes.ID.String())
				return
			}
		}()
	}

	return &bookingRes, nil
}

func (b *bookingUseCase) CancelBooking(ctx context.Context, bookingId, userId string) (*entity.Booking, error) {
	UUIDBookingID, err := uuid.Parse(bookingId)
	if err != nil {
		return nil, ErrInvalidBookingID
	}
	UUIDUserID, err := uuid.Parse(userId)
	if err != nil {
		return nil, ErrInvalidUserID
	}

	var bookingResp entity.Booking

	err = b.txManager.WithTx(ctx, func(tx repository.TxRepository) error {

		// получим бронь по ID
		booking, err := tx.Bookings().GetBookingByID(ctx, UUIDBookingID)
		if err != nil {
			if errors.Is(err, repository.ErrBookingNotFound) {
				return ErrBookingNotFound
			}

			return fmt.Errorf("[booking useCase | CancelBooking]: %w", err)
		}

		// проверим, принадлежить ли бронь пользователю
		if booking.UserID != UUIDUserID {
			return ErrAnotherUserBooking
		}

		if booking.Status == entity.BookingStatusCanceled {
			bookingResp = *booking
			return nil
		}

		// если бронь активна, отменим
		err = tx.Bookings().ChangeStatus(ctx, string(entity.BookingStatusCanceled), UUIDBookingID)
		if err != nil {
			return fmt.Errorf("[booking useCase | CancelBooking]: %w", err)
		}

		bookingResp = *booking
		bookingResp.Status = entity.BookingStatusCanceled

		return nil
	})

	if err != nil {
		return nil, err
	}

	return &bookingResp, err
}

func (b *bookingUseCase) GetUserBookings(ctx context.Context, userId string) ([]*entity.Booking, error) {
	UUIDUserID, err := uuid.Parse(userId)
	if err != nil {
		return nil, ErrInvalidUserID
	}

	var bookingsResp []*entity.Booking

	err = b.txManager.WithTx(ctx, func(tx repository.TxRepository) error {
		var err error
		bookingsResp, err = tx.Bookings().GetUserBookings(ctx, UUIDUserID)
		if err != nil {
			return fmt.Errorf("[booking useCase | GetUserBookings]: %w", err)
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	return bookingsResp, nil
}

func (b *bookingUseCase) GetAllBookings(ctx context.Context, page, pageSize int) ([]*entity.Booking, int, error) {
	var (
		total    int
		bookings []*entity.Booking
	)

	err := b.txManager.WithTx(ctx, func(tx repository.TxRepository) error {
		var err error
		bookings, total, err = tx.Bookings().GetAllBookings(ctx, page, pageSize)
		if err != nil {
			return fmt.Errorf("[booking useCase | GetAllBookings]: %w", err)
		}
		return nil
	})
	if err != nil {
		return nil, 0, err
	}

	return bookings, total, nil
}
