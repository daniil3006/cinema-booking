package service

import (
	cacheRedis "cinema-booking/internal/cache/redis"
	"cinema-booking/internal/domain"
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	UniqueViolationCode = "23505"
)

type BookingRepository interface {
	Create(ctx context.Context, booking domain.Booking, tx pgx.Tx) (int64, error)
	FindByID(ctx context.Context, bookingID int64) (domain.Booking, error)
	FindByUserID(ctx context.Context, userID domain.UserID) ([]domain.Booking, error)
	IsExistsByUserIDAndShowID(ctx context.Context, userID domain.UserID, showID int64) (bool, error)
	DeleteByID(ctx context.Context, bookingID int64) error
}

type BookingService struct {
	db                *pgxpool.Pool
	bookingRepository BookingRepository
	seatCache         *cacheRedis.SeatCache
}

func NewBookingService(bookingRepository BookingRepository, db *pgxpool.Pool,
	seatCache *cacheRedis.SeatCache) *BookingService {
	return &BookingService{bookingRepository: bookingRepository, db: db, seatCache: seatCache}
}

func (s *BookingService) BookSeat(ctx context.Context, booking domain.Booking) (int64, error) {
	exists, err := s.bookingRepository.IsExistsByUserIDAndShowID(ctx, booking.UserID, booking.ShowID)
	if err != nil {
		return 0, err
	}

	if exists {
		return 0, domain.ErrUserAlreadyHabeBooking
	}

	tx, err := s.db.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback(ctx)

	bookingID, err := s.bookingRepository.Create(ctx, booking, tx)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) {
			if pgErr.Code == UniqueViolationCode {
				return 0, domain.ErrSeatAlreadyTaken
			}
		}
		return 0, err
	}

	if err = tx.Commit(ctx); err != nil {
		return 0, err
	}

	_ = s.seatCache.DeleteSeats(ctx, booking.ShowID)

	return bookingID, nil
}

func (s *BookingService) GetByUserID(ctx context.Context, userID domain.UserID) ([]domain.Booking, error) {
	bookings, err := s.bookingRepository.FindByUserID(ctx, userID)

	return bookings, err
}

func (s *BookingService) GetByID(ctx context.Context, bookingID int64) (domain.Booking, error) {
	booking, err := s.bookingRepository.FindByID(ctx, bookingID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.Booking{}, domain.ErrBookingNotFound
		}
		return domain.Booking{}, err
	}
	return booking, nil
}

func (s *BookingService) DeleteByID(ctx context.Context, bookingID int64) error {
	booking, err := s.bookingRepository.FindByID(ctx, bookingID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.ErrBookingNotFound
		}
		return err
	}

	err = s.bookingRepository.DeleteByID(ctx, bookingID)
	_ = s.seatCache.DeleteSeats(ctx, booking.ShowID)

	return err
}
