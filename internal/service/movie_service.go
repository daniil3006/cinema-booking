package service

import (
	cacheRedis "cinema-booking/internal/cache/redis"
	"cinema-booking/internal/domain"
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/redis/go-redis/v9"
)

type MovieRepository interface {
	Create(ctx context.Context, movie domain.Movie) (int64, error)
	FindByID(ctx context.Context, movieID int64) (domain.Movie, error)
}

type MovieService struct {
	movieRepository MovieRepository
	movieCache      *cacheRedis.MovieCache
}

func NewMovieService(movieRepository MovieRepository, movieCache *cacheRedis.MovieCache) *MovieService {
	return &MovieService{movieRepository: movieRepository, movieCache: movieCache}
}

func (s *MovieService) GetByID(ctx context.Context, movieID int64) (domain.Movie, error) {
	movie, err := s.movieCache.GetByID(ctx, movieID)
	if err == nil {
		return movie, nil
	}

	if !errors.Is(err, redis.Nil) {
		return domain.Movie{}, err
	}

	movie, err = s.movieRepository.FindByID(ctx, movieID)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.Movie{}, domain.ErrMovieNotFound
		}
		return domain.Movie{}, err
	}

	_ = s.movieCache.SetMovie(ctx, movie)

	return movie, nil
}

func (s *MovieService) Create(ctx context.Context, movie domain.Movie) (int64, error) {
	movieID, err := s.movieRepository.Create(ctx, movie)

	return movieID, err
}
