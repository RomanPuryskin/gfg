package dto

import "github.com/booking_service/internal/domain/entity"

type CreateScheduleRequest struct {
	RoomID     string `json:"roomId"`
	DaysOfWeek []int  `json:"daysOfWeek"`
	StartTime  string `json:"startTime"` //HH:MM
	EndTime    string `json:"endTime"`   //HH:MM
}

type CreateScheduleResponse struct {
	Schedule entity.Schedule `json:"schedule"`
}
