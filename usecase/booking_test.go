package usecase

import (
	"context"
	"testing"
	"time"

	"github.com/booking_service/internal/domain/entity"
	"github.com/booking_service/internal/repository"

	"github.com/booking_service/internal/usecase/mocks"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestBookingUsecase_CancelBooking(t *testing.T) {
	userID := uuid.New()
	otherUserID := uuid.New()
	bookingID := uuid.New()

	tests := []struct {
		name           string
		bookingID      string
		userID         string
		setupMocks     func(*mocks.MockBookingRepository)
		expectedErr    error
		expectedStatus string
	}{
		{
			name:        "invalid bookingID",
			bookingID:   "invalid",
			userID:      userID.String(),
			setupMocks:  func(m *mocks.MockBookingRepository) {},
			expectedErr: ErrInvalidBookingID,
		},
		{
			name:        "invalid userID",
			bookingID:   bookingID.String(),
			userID:      "invalid",
			setupMocks:  func(m *mocks.MockBookingRepository) {},
			expectedErr: ErrInvalidUserID,
		},
		{
			name:      "booking not found",
			bookingID: bookingID.String(),
			userID:    userID.String(),
			setupMocks: func(m *mocks.MockBookingRepository) {
				m.On("GetBookingByID", mock.Anything, bookingID).Return(nil, repository.ErrBookingNotFound)
			},
			expectedErr: ErrBookingNotFound,
		},
		{
			name:      "booking belongs to another user",
			bookingID: bookingID.String(),
			userID:    userID.String(),
			setupMocks: func(m *mocks.MockBookingRepository) {
				m.On("GetBookingByID", mock.Anything, bookingID).Return(&entity.Booking{
					ID:     bookingID,
					UserID: otherUserID,
					Status: entity.BookingStatusActive,
				}, nil)
			},
			expectedErr: ErrAnotherUserBooking,
		},
		{
			name:      "cancel active booking success",
			bookingID: bookingID.String(),
			userID:    userID.String(),
			setupMocks: func(m *mocks.MockBookingRepository) {
				m.On("GetBookingByID", mock.Anything, bookingID).Return(&entity.Booking{
					ID:     bookingID,
					UserID: userID,
					Status: entity.BookingStatusActive,
				}, nil)
				m.On("ChangeStatus", mock.Anything, string(entity.BookingStatusCanceled), bookingID).Return(nil)
			},
			expectedErr:    nil,
			expectedStatus: string(entity.BookingStatusCanceled),
		},
		{
			name:      "already canceled booking",
			bookingID: bookingID.String(),
			userID:    userID.String(),
			setupMocks: func(m *mocks.MockBookingRepository) {
				m.On("GetBookingByID", mock.Anything, bookingID).Return(&entity.Booking{
					ID:     bookingID,
					UserID: userID,
					Status: entity.BookingStatusCanceled,
				}, nil)
			},
			expectedErr:    nil,
			expectedStatus: string(entity.BookingStatusCanceled),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockBookings := new(mocks.MockBookingRepository)
			if tt.setupMocks != nil {
				tt.setupMocks(mockBookings)
			}

			mockTx := &mocks.MockTxRepo{MockBookingRepo: mockBookings}
			mockTxManager := &mocks.MockTxManager{TxRepo: mockTx}

			uc := NewBookingUseCase(mockTxManager, nil)

			booking, err := uc.CancelBooking(context.Background(), tt.bookingID, tt.userID)

			if tt.expectedErr != nil {
				assert.NotNil(t, err)
				assert.ErrorIs(t, err, tt.expectedErr)
				assert.Nil(t, booking)
			} else {
				assert.Nil(t, err)
				assert.NotNil(t, booking)
				assert.Equal(t, tt.expectedStatus, string(booking.Status))
				// ConferenceLink может быть nil, поэтому проверяем просто тип
				if booking.ConferenceLink != nil {
					assert.IsType(t, new(string), booking.ConferenceLink)
				}
			}

			mockBookings.AssertExpectations(t)
		})
	}
}

func TestBookingUseCase_GetUserBookings(t *testing.T) {
	userID := uuid.New()

	tests := []struct {
		name        string
		userIDStr   string
		setupMocks  func(*mocks.MockBookingRepository)
		expectedErr error
		expectedLen int
	}{
		{
			name:        "invalid userID",
			userIDStr:   "invalid",
			setupMocks:  func(m *mocks.MockBookingRepository) {},
			expectedErr: ErrInvalidUserID,
		},
		{
			name:      "user has some bookings",
			userIDStr: userID.String(),
			setupMocks: func(m *mocks.MockBookingRepository) {
				m.On("GetUserBookings", mock.Anything, userID).Return([]*entity.Booking{
					{
						ID:             uuid.New(),
						SlotID:         uuid.New(),
						UserID:         userID,
						Status:         entity.BookingStatusActive,
						ConferenceLink: nil,
						CreatedAt:      time.Now(),
					},
					{
						ID:             uuid.New(),
						SlotID:         uuid.New(),
						UserID:         userID,
						Status:         entity.BookingStatusCanceled,
						ConferenceLink: nil,
						CreatedAt:      time.Now(),
					},
				}, nil)
			},
			expectedErr: nil,
			expectedLen: 2,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockBookings := new(mocks.MockBookingRepository)
			if tt.setupMocks != nil {
				tt.setupMocks(mockBookings)
			}

			mockTx := &mocks.MockTxRepo{MockBookingRepo: mockBookings}
			mockTxManager := &mocks.MockTxManager{TxRepo: mockTx}

			uc := NewBookingUseCase(mockTxManager, nil)

			bookings, err := uc.GetUserBookings(context.Background(), tt.userIDStr)

			if tt.expectedErr != nil {
				assert.NotNil(t, err)
				assert.ErrorIs(t, err, tt.expectedErr)
				assert.Nil(t, bookings)
			} else {
				assert.Nil(t, err)
				assert.NotNil(t, bookings)
				assert.Len(t, bookings, tt.expectedLen)
			}

			mockBookings.AssertExpectations(t)
		})
	}
}

func TestBookingUseCase_GetAllBookings(t *testing.T) {
	tests := []struct {
		name          string
		page          int
		pageSize      int
		setupMocks    func(*mocks.MockBookingRepository)
		expectedErr   error
		expectedCount int
		expectedTotal int
	}{
		{
			name:     "no bookings",
			page:     1,
			pageSize: 10,
			setupMocks: func(m *mocks.MockBookingRepository) {
				m.On("GetAllBookings", mock.Anything, 1, 10).Return([]*entity.Booking{}, 0, nil)
			},
			expectedErr:   nil,
			expectedCount: 0,
			expectedTotal: 0,
		},
		{
			name:     "some bookings",
			page:     1,
			pageSize: 2,
			setupMocks: func(m *mocks.MockBookingRepository) {
				userID := uuid.New()
				m.On("GetAllBookings", mock.Anything, 1, 2).Return([]*entity.Booking{
					{
						ID:             uuid.New(),
						SlotID:         uuid.New(),
						UserID:         userID,
						Status:         entity.BookingStatusActive,
						ConferenceLink: nil,
						CreatedAt:      time.Now(),
					},
					{
						ID:             uuid.New(),
						SlotID:         uuid.New(),
						UserID:         userID,
						Status:         entity.BookingStatusCanceled,
						ConferenceLink: nil,
						CreatedAt:      time.Now(),
					},
				}, 2, nil)
			},
			expectedErr:   nil,
			expectedCount: 2,
			expectedTotal: 2,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockBookings := new(mocks.MockBookingRepository)
			if tt.setupMocks != nil {
				tt.setupMocks(mockBookings)
			}

			mockTx := &mocks.MockTxRepo{MockBookingRepo: mockBookings}
			mockTxManager := &mocks.MockTxManager{TxRepo: mockTx}

			uc := NewBookingUseCase(mockTxManager, nil)

			bookings, total, err := uc.GetAllBookings(context.Background(), tt.page, tt.pageSize)

			if tt.expectedErr != nil {
				assert.NotNil(t, err)
				assert.Nil(t, bookings)
				assert.Equal(t, 0, total)
			} else {
				assert.Nil(t, err)
				assert.NotNil(t, bookings)
				assert.Len(t, bookings, tt.expectedCount)
				assert.Equal(t, tt.expectedTotal, total)
			}

			mockBookings.AssertExpectations(t)
		})
	}
}

func TestBookingUsease_CreateBookingSuccess(t *testing.T) {
	userID := uuid.New()
	slotID := uuid.New()
	roomID := uuid.New()

	mockBookings := new(mocks.MockBookingRepository)
	mockSlot := new(mocks.MockSlotRepository)

	mockTx := &mocks.MockTxRepo{
		MockBookingRepo: mockBookings,
		MockSlotRepo:    mockSlot,
	}

	mockTxManager := &mocks.MockTxManager{TxRepo: mockTx}

	// мокаем внешний сервис конференции
	mockConfServ := new(mocks.MockConferenceService)

	uc := NewBookingUseCase(mockTxManager, mockConfServ)

	// мокаем вызовы внутри транзакции
	slot := &entity.Slot{
		ID:     slotID,
		RoomID: roomID,
		Start:  time.Now().Add(1 * time.Hour).UTC(),
		End:    time.Now().Add(2 * time.Hour).UTC(),
	}

	mockSlot.
		On("GetSlotByID", mock.Anything, slotID).
		Return(slot, nil)

	mockBookings.
		On("IsSLotBooked", mock.Anything, slotID).
		Return(false, nil)

	mockBookings.
		On("CreateBooking", mock.Anything, mock.AnythingOfType("*entity.Booking")).
		Return(nil)

	mockConfServ.
		On("CreateLink", mock.Anything, mock.AnythingOfType("string")).
		Return("https://example.com/meet", nil)

	mockBookings.
		On("SaveLinkToBooking", mock.Anything, mock.Anything, mock.AnythingOfType("string")).
		Return(nil)

	// вызываем usecase
	booking, err := uc.CreateBooking(context.Background(), userID.String(), slotID.String(), true)
	// подождем немного, чтобы горутина успела вызвать SaveLinkToBooking
	time.Sleep(300 * time.Millisecond)

	assert.Nil(t, err)
	assert.NotNil(t, booking)
	assert.Equal(t, userID, booking.UserID)
	assert.Equal(t, slotID, booking.SlotID)
	assert.Equal(t, entity.BookingStatusActive, booking.Status)

	// проверяем, что все ожидаемые вызовы репозиториев и сервиса были сделаны
	mockSlot.AssertExpectations(t)
	mockBookings.AssertExpectations(t)
	mockConfServ.AssertExpectations(t)
}
