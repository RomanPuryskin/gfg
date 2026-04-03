package dto

const (
	CodeInvalidRequest    = "INVALID_REQUEST"
	CodeUnauthorized      = "UNAUTHORIZED"
	CodeNotFound          = "NOT_FOUND"
	CodeRoomNotFound      = "ROOM_NOT_FOUND"
	CodeSlotNotFound      = "SLOT_NOT_FOUND"
	CodeSlotAlreadyBooked = "SLOT_ALREADY_BOOKED"
	CodeBookingNotFound   = "BOOKING_NOT_FOUND"
	CodeForbidden         = "FORBIDDEN"
	CodeScheduleExists    = "SCHEDULE_EXISTS"
	CodeInternalError     = "INTERNAL_ERROR"
)

type ErrorResponse struct {
	Error ErrorDetail `json:"error"`
}

type ErrorDetail struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type InternalErrorResponse struct {
	Error ErrorDetail `json:"error"`
}

func NewErrorResponse(code, msg string) *ErrorResponse {
	return &ErrorResponse{
		ErrorDetail{
			Code:    code,
			Message: msg,
		},
	}
}

func NewInternalErrorResponse(msg string) *InternalErrorResponse {
	return &InternalErrorResponse{
		ErrorDetail{
			Code:    CodeInternalError,
			Message: msg,
		},
	}
}
