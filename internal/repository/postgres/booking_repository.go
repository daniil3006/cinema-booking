package postgres

import (
	"cinema-booking/internal/domain"
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type BookingRepository struct {
	db *pgxpool.Pool
}

func NewBookingRepository(db *pgxpool.Pool) *BookingRepository {
	return &BookingRepository{db: db}
}

func (r *BookingRepository) Create(ctx context.Context, booking domain.Booking, tx pgx.Tx) (int64, error) {
	query := `INSERT INTO bookings (user_id, show_id, seat_id)
VALUES ($1, $2, $3)
RETURNING id`

	row := tx.QueryRow(ctx, query, booking.UserID, booking.ShowID, booking.SeatID)

	var bookingID int64
	err := row.Scan(&bookingID)

	return bookingID, err
}

func (r *BookingRepository) FindByID(ctx context.Context, bookingID int64) (domain.Booking, error) {
	query := `SELECT id, user_id, show_id, seat_id FROM bookings
WHERE id =  $1`

	row := r.db.QueryRow(ctx, query, bookingID)

	var booking domain.Booking
	err := row.Scan(&booking.ID, &booking.UserID, &booking.ShowID, &booking.SeatID)

	return booking, err
}

func (r *BookingRepository) FindByUserID(ctx context.Context, userID domain.UserID) ([]domain.Booking, error) {
	query := `SELECT id, user_id, show_id, seat_id FROM bookings
WHERE user_id =  $1`

	rows, err := r.db.Query(ctx, query, userID)

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var bookings []domain.Booking
	for rows.Next() {
		var booking domain.Booking
		err = rows.Scan(&booking.ID, &booking.UserID, &booking.ShowID, &booking.SeatID)

		if err != nil {
			return nil, err
		}

		bookings = append(bookings, booking)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return bookings, nil
}

func (r *BookingRepository) IsExistsByUserIDAndShowID(ctx context.Context, userID domain.UserID, showID int64) (bool, error) {
	query := `SELECT EXISTS(
SELECT 1 FROM bookings
WHERE user_id = $1 AND show_id = $2
)`

	row := r.db.QueryRow(ctx, query, userID, showID)

	var exists bool
	err := row.Scan(&exists)

	if err != nil {
		return false, err
	}

	return exists, nil
}

func (r *BookingRepository) DeleteByID(ctx context.Context, bookingID int64) error {
	query := `DELETE FROM bookings
WHERE id = $1`

	conn, err := r.db.Exec(ctx, query, bookingID)

	if err != nil {
		return err
	}

	if conn.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}

	return nil
}
