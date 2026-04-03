package entity

import (
	"regexp"
	"time"

	"github.com/google/uuid"
)

type Schedule struct {
	ID         uuid.UUID `json:"id"`
	RoomID     uuid.UUID `json:"roomId"`
	DaysOfWeek []int     `json:"daysOfWeek"`
	StartTime  string    `json:"startTime"`
	EndTime    string    `json:"endTime"`
}

func IsValidWeekDays(days []int) bool {
	for _, day := range days {
		if day < 1 || day > 7 {
			return false
		}
	}
	return true
}

func ContainsDay(day int, days []int) bool {
	for _, d := range days {
		if d == day {
			return true
		}
	}
	return false
}

func IsValidTime(time string) (bool, error) {
	return regexp.MatchString(`^([01]?[0-9]|2[0-3]):[0-5][0-9]$`, time)
}

func IsValidTimeInterval(start, end string) bool {
	startTime, err := time.Parse("15:04", start)
	if err != nil {
		return false
	}

	endTime, err := time.Parse("15:04", end)
	if err != nil {
		return false
	}

	return endTime.After(startTime)
}
