package service

import (
	cacheRedis "cinema-booking/internal/cache/redis"
	"cinema-booking/internal/domain"
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/redis/go-redis/v9"
)

type ShowRepository interface {
	Create(ctx context.Context, show domain.Show) (int64, error)
	FindByID(ctx context.Context, showID int64) (domain.Show, error)
	FindByMovieID(ctx context.Context, movieID int64) ([]domain.Show, error)
	Find(ctx context.Context, showFilter domain.ShowFilter) ([]domain.Show, error)
	FindByTimeRange(ctx context.Context, from, to time.Time) ([]domain.Show, error)
	CheckTimeIntersection(ctx context.Context, hallID int64, start, end time.Time) (bool, error)
}

type SeatRepository interface {
	FindByShowID(ctx context.Context, showID int64) ([]domain.SeatAvailability, error)
}

type ShowService struct {
	showRepository  ShowRepository
	movieRepository MovieRepository
	seatRepository  SeatRepository
	seatCache       *cacheRedis.SeatCache
}

func NewShowService(showRepository ShowRepository, seatRepository SeatRepository, movieRepository MovieRepository,
	seatCache *cacheRedis.SeatCache) *ShowService {
	return &ShowService{showRepository: showRepository, seatRepository: seatRepository, movieRepository: movieRepository,
		seatCache: seatCache}
}

func (s *ShowService) GetShows(ctx context.Context, movieID int64, date time.Time) ([]domain.Show, error) {
	var from, to time.Time
	if !date.IsZero() {
		from = date.Truncate(time.Hour * 24)
		to = from.Add(time.Hour * 24)
	}
	shows, err := s.showRepository.Find(ctx, domain.ShowFilter{
		MovieID: movieID,
		From:    from,
		To:      to,
	})

	return shows, err
}

func (s *ShowService) GetByID(ctx context.Context, showID int64) (domain.Show, error) {
	show, err := s.showRepository.FindByID(ctx, showID)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.Show{}, domain.ErrShowNotFound
		}
		return domain.Show{}, err
	}

	return show, err
}

func (s *ShowService) GetSeats(ctx context.Context, showID int64) ([]domain.SeatAvailability, error) {
	seats, err := s.seatCache.GetByShowID(ctx, showID)
	if err == nil {
		return seats, nil
	}

	if !errors.Is(err, redis.Nil) {
		return nil, err
	}

	seats, err = s.seatRepository.FindByShowID(ctx, showID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrShowNotFound
		}
		return nil, err
	}

	_ = s.seatCache.SetSeats(ctx, showID, seats)

	return seats, err
}

func (s *ShowService) Create(ctx context.Context, show domain.Show) (int64, error) {
	movie, err := s.movieRepository.FindByID(ctx, show.MovieID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return 0, domain.ErrMovieNotFound
		}
		return 0, err
	}

	endOfShow := show.StartTime.Add(movie.Duration)
	exists, err := s.showRepository.CheckTimeIntersection(ctx, show.HallID, show.StartTime, endOfShow)

	if err != nil {
		return 0, err
	}

	if exists {
		return 0, domain.ErrTimeIntersection
	}

	showID, err := s.showRepository.Create(ctx, show)

	if err != nil {
		return 0, err
	}

	return showID, nil
}
