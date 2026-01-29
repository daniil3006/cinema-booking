package show

import (
	"cinema-booking/internal/domain"
	"time"
)

type CreateRequest struct {
	MovieID   int64     `json:"movie_id"`
	HallID    int64     `json:"hall_id"`
	StartTime time.Time `json:"start_time"`
}

type Response struct {
	ID        int64     `json:"id"`
	MovieID   int64     `json:"movie_id"`
	HallID    int64     `json:"hall_id"`
	StartTime time.Time `json:"start_time"`
}

type SeatResponse struct {
	ID           int64
	Row          int
	Number       int
	Availability bool
}

func SeatAvailabilityToSeatResponse(seat domain.SeatAvailability) SeatResponse {
	return SeatResponse{
		ID:           seat.ID,
		Row:          seat.Row,
		Number:       seat.Number,
		Availability: seat.Available,
	}
}

func (c *CreateRequest) Validate() bool {
	if c.MovieID <= 0 {
		return false
	}
	if c.HallID <= 0 {
		return false
	}
	return true
}

func CreateRequestToDomain(req CreateRequest) domain.Show {
	return domain.Show{
		MovieID:   req.MovieID,
		HallID:    req.HallID,
		StartTime: req.StartTime,
	}
}

func DomainToResponse(show domain.Show) Response {
	return Response{
		ID:        show.ID,
		MovieID:   show.MovieID,
		HallID:    show.HallID,
		StartTime: show.StartTime,
	}
}
