package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/booking_service/internal/domain/entity"
	"github.com/booking_service/pkg/utils"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

var (
	ErrScheduleNotFound = errors.New("schedule not found")
)

type ScheduleRepository interface {
	CreateSchedule(ctx context.Context, schedule *entity.Schedule) error
	ScheduleExistsForRoom(ctx context.Context, roomID uuid.UUID) (bool, error)
	GetScheduleForRoom(ctx context.Context, roomID uuid.UUID) (*entity.Schedule, error)
}

type scheduleRepository struct {
	db querier
}

func NewScheduleRepository(db querier) *scheduleRepository {
	return &scheduleRepository{db: db}
}

func (s *scheduleRepository) CreateSchedule(ctx context.Context, schedule *entity.Schedule) error {

	startTime := utils.ValidHHMMToTime(schedule.StartTime)
	endTime := utils.ValidHHMMToTime(schedule.EndTime)

	query := `INSERT INTO schedule(id, room_id, days_of_week, start_time, end_time)
			  VALUES($1, $2, $3, $4, $5)`

	_, err := s.db.Exec(ctx, query, schedule.ID, schedule.RoomID, schedule.DaysOfWeek, startTime, endTime)
	if err != nil {
		return fmt.Errorf("[scheduleRepo | CreateSchedule]: %w", err)
	}

	return nil
}

func (s *scheduleRepository) ScheduleExistsForRoom(ctx context.Context, roomID uuid.UUID) (bool, error) {
	var exists bool

	query := `SELECT EXISTS(SELECT 1 FROM schedule WHERE room_id = $1)`

	err := s.db.QueryRow(ctx, query, roomID).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("[scheduleRepo | ScheduleExistsForRoom]: %w", err)
	}
	return exists, nil
}

func (s *scheduleRepository) GetScheduleForRoom(ctx context.Context, roomID uuid.UUID) (*entity.Schedule, error) {
	var (
		sched     entity.Schedule
		startTime time.Time
		endTime   time.Time
	)
	query := `SELECT id, room_id, days_of_week, start_time, end_time
			  from schedule
			  WHERE room_id = $1`

	err := s.db.QueryRow(ctx, query, roomID).Scan(&sched.ID, &sched.RoomID, &sched.DaysOfWeek, &startTime, &endTime)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrScheduleNotFound
		}
		return nil, fmt.Errorf("[scheduleRepo | GetScheduleForRoom]: %w", err)
	}

	// преобразуем startTime и endTime из time.Time в string HH:MM
	sched.StartTime = utils.TimeToHHMMString(startTime)
	sched.EndTime = utils.TimeToHHMMString(endTime)

	return &sched, nil
}
