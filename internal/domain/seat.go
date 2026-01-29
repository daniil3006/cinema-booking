package domain

import "errors"

type Seat struct {
	ID     int64
	HallID int64
	Raw    int
	Number int
}

type SeatAvailability struct {
	ID        int64
	Row       int
	Number    int
	Available bool
}

var ErrSeatAlreadyTaken = errors.New("seat already taken")
