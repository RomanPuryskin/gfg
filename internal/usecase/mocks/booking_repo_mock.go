package mocks

import (
	"context"

	"github.com/booking_service/internal/domain/entity"
	"github.com/google/uuid"
	"github.com/stretchr/testify/mock"
)

type MockBookingRepository struct {
	mock.Mock
}

func (m *MockBookingRepository) CreateBooking(ctx context.Context, booking *entity.Booking) error {
	args := m.Called(ctx, booking)
	return args.Error(0)
}

func (m *MockBookingRepository) IsSLotBooked(ctx context.Context, slotId uuid.UUID) (bool, error) {
	args := m.Called(ctx, slotId)
	return args.Bool(0), args.Error(1)
}

func (m *MockBookingRepository) GetBookingByID(ctx context.Context, bookingId uuid.UUID) (*entity.Booking, error) {
	args := m.Called(ctx, bookingId)
	if r, ok := args.Get(0).(*entity.Booking); ok {
		return r, args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockBookingRepository) ChangeStatus(ctx context.Context, status string, bookingId uuid.UUID) error {
	args := m.Called(ctx, status, bookingId)
	return args.Error(0)
}

func (m *MockBookingRepository) GetUserBookings(ctx context.Context, userId uuid.UUID) ([]*entity.Booking, error) {
	args := m.Called(ctx, userId)
	if r, ok := args.Get(0).([]*entity.Booking); ok {
		return r, args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockBookingRepository) GetAllBookings(ctx context.Context, page, pageSize int) ([]*entity.Booking, int, error) {
	args := m.Called(ctx, page, pageSize)
	if r, ok := args.Get(0).([]*entity.Booking); ok {
		return r, args.Int(1), args.Error(2)
	}
	return nil, 0, args.Error(2)
}

func (m *MockBookingRepository) SaveLinkToBooking(ctx context.Context, bookingId uuid.UUID, link string) error {
	args := m.Called(ctx, bookingId, link)
	return args.Error(0)
}
