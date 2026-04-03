package dto

var (
	PageBookingDefault     = 1
	PageSizeBookingDefault = 20
	PageSizeMinimum        = 1
	PageSizeMaximum        = 100
)

type Pagination struct {
	Page     int `json:"page"`
	PageSize int `json:"pageSize"`
	Total    int `json:"total"`
}
