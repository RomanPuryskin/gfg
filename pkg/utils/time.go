package utils

import "time"

func ValidHHMMToTime(t string) time.Time {
	resTime, _ := time.Parse("15:04", t)
	return resTime.UTC()
}

func TimeToHHMMString(t time.Time) string {
	return t.Format("15:04")
}
