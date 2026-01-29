package postgres

import (
	"cinema-booking/internal/domain"
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

type SeatRepository struct {
	db *pgxpool.Pool
}

func NewSeatRepository(db *pgxpool.Pool) *SeatRepository {
	return &SeatRepository{db: db}
}

func (r *SeatRepository) FindByShowID(ctx context.Context, showID int64) ([]domain.SeatAvailability, error) {
	query := `SELECT 
	s.id, 
	s.row_number, 
	s.seat_number, 
	NOT EXISTS (
		SELECT 1
		FROM bookings b
		WHERE b.show_id = $1 AND b.seat_id = s.id
	) AS available 
FROM seats s
WHERE s.hall_id = (
	SELECT hall_id 
	FROM shows
	WHERE id = $1
)
ORDER BY s.row_number, s.seat_number`

	rows, err := r.db.Query(ctx, query, showID)

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var seats []domain.SeatAvailability
	for rows.Next() {
		var seat domain.SeatAvailability
		err = rows.Scan(&seat.ID, &seat.Row, &seat.Number, &seat.Available)
		if err != nil {
			return nil, err
		}

		seats = append(seats, seat)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return seats, nil
}
