package movie

import (
	"cinema-booking/internal/domain"
	"time"
)

type CreateRequest struct {
	Title           string `json:"title"`
	AgeLimit        string `json:"age_limit"`
	DurationMinutes int    `json:"duration_minutes"`
	Description     string `json:"description"`
}

type Response struct {
	ID              int64  `json:"id"`
	Title           string `json:"title"`
	AgeLimit        string `json:"age_limit"`
	DurationMinutes int    `json:"duration_minutes"`
	Description     string `json:"description"`
}

func (c *CreateRequest) Validate() bool {
	if c.Title == "" {
		return false
	}
	if c.AgeLimit == "" {
		return false
	}
	if c.DurationMinutes < 0 {
		return false
	}
	if c.Description == "" {
		return false
	}
	return true
}

func DomainToResponse(movie domain.Movie) Response {
	return Response{
		ID:              movie.ID,
		Title:           movie.Title,
		AgeLimit:        movie.AgeLimit,
		DurationMinutes: int(movie.Duration.Minutes()),
		Description:     movie.Description,
	}
}

func CreateRequestToDomain(req CreateRequest) domain.Movie {
	return domain.Movie{
		Title:       req.Title,
		AgeLimit:    req.AgeLimit,
		Duration:    time.Duration(req.DurationMinutes),
		Description: req.Description,
	}
}
