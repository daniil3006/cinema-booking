package domain

import "errors"

type Booking struct {
	ID     int64
	UserID UserID
	ShowID int64
	SeatID int64
}

var ErrBookingNotFound = errors.New("booking not found")
var ErrUserAlreadyHabeBooking = errors.New("user already have booking")
