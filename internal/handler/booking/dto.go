package booking

import "cinema-booking/internal/domain"

type CreateRequest struct {
	ShowID int64 `json:"show_id"`
	SeatID int64 `json:"seat_id"`
}

type Response struct {
	ID     int64 `json:"id"`
	ShowID int64 `json:"show_id"`
	SeatID int64 `json:"seat_id"`
}

func (c *CreateRequest) Validate() bool {
	if c.ShowID <= 0 {
		return false
	}
	if c.SeatID <= 0 {
		return false
	}
	return true
}

func CreateRequestToDomain(userID domain.UserID, req CreateRequest) domain.Booking {
	return domain.Booking{
		UserID: userID,
		ShowID: req.ShowID,
		SeatID: req.SeatID,
	}
}

func DomainToResponse(booking domain.Booking) Response {
	return Response{
		ID:     booking.ID,
		ShowID: booking.ShowID,
		SeatID: booking.SeatID,
	}
}
