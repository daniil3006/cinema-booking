package domain

import (
	"errors"
	"time"
)

type Movie struct {
	ID          int64
	Title       string
	AgeLimit    string
	Duration    time.Duration
	Description string
}

var ErrMovieNotFound = errors.New("movie not found")
