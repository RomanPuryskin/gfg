package mocks

import (
	"context"

	"github.com/booking_service/internal/repository"
)

type MockTxRepo struct {
	MockUserRepo     *MockUserRepository
	MockRoomRepo     *MockRoomRepository
	MockScheduleRepo *MockScheduleRepository
	MockSlotRepo     *MockSlotRepository
	MockBookingRepo  *MockBookingRepository
}

func (m *MockTxRepo) Users() repository.UserRepository {
	return m.MockUserRepo
}
func (m *MockTxRepo) Rooms() repository.RoomRepository {
	return m.MockRoomRepo
}
func (m *MockTxRepo) Schedules() repository.ScheduleRepository {
	return m.MockScheduleRepo
}
func (m *MockTxRepo) Slots() repository.SlotRepository {
	return m.MockSlotRepo
}
func (m *MockTxRepo) Bookings() repository.BookingRepository {
	return m.MockBookingRepo
}
func (m *MockTxRepo) Commit(ctx context.Context) error   { return nil }
func (m *MockTxRepo) Rollback(ctx context.Context) error { return nil }

type MockTxManager struct {
	TxRepo repository.TxRepository
}

func (m *MockTxManager) WithTx(ctx context.Context, fn func(repository.TxRepository) error) error {
	return fn(m.TxRepo)
}
