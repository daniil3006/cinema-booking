package domain

import (
	"errors"
	"time"
)

type Show struct {
	ID        int64
	MovieID   int64
	HallID    int64
	StartTime time.Time
}

type ShowFilter struct {
	MovieID int64
	From    time.Time
	To      time.Time
}

var ErrShowNotFound = errors.New("show not found")
var ErrInvalidTimeRange = errors.New("invalid time range")
var ErrTimeIntersection = errors.New("time intersection")
