package postgres

import (
	"cinema-booking/internal/domain"
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type ShowRepository struct {
	db *pgxpool.Pool
}

func NewShowRepository(db *pgxpool.Pool) *ShowRepository {
	return &ShowRepository{db: db}
}

func (r *ShowRepository) Find(ctx context.Context, showFilter domain.ShowFilter) ([]domain.Show, error) {
	query := `SELECT id, movie_id, hall_id, start_time FROM shows
WHERE 1=1`

	n := 1
	var args []any

	if showFilter.MovieID != 0 {
		query += fmt.Sprintf(` AND movie_id = $%d`, n)
		args = append(args, showFilter.MovieID)
		n++
	}
	if !showFilter.From.IsZero() {
		query += fmt.Sprintf(` AND start_time >= $%d`, n)
		args = append(args, showFilter.From)
		n++
	}
	if !showFilter.To.IsZero() {
		query += fmt.Sprintf(` AND start_time < $%d`, n)
		args = append(args, showFilter.To)
		n++
	}

	query += ` ORDER BY start_time`

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var shows []domain.Show
	for rows.Next() {
		var show domain.Show
		err = rows.Scan(&show.ID, &show.MovieID, &show.HallID, &show.StartTime)
		if err != nil {
			return nil, err
		}
		shows = append(shows, show)
	}

	return shows, nil
}

func (r *ShowRepository) Create(ctx context.Context, show domain.Show) (int64, error) {
	query := `INSERT INTO shows (movie_id, hall_id, start_time)
VALUES ($1, $2, $3)
RETURNING id`

	row := r.db.QueryRow(ctx, query, show.MovieID, show.HallID, show.StartTime)

	var showID int64
	err := row.Scan(&showID)

	return showID, err
}

func (r *ShowRepository) FindByID(ctx context.Context, showID int64) (domain.Show, error) {
	query := `SELECT id, movie_id, hall_id, start_time FROM shows
WHERE id = $1`

	row := r.db.QueryRow(ctx, query, showID)

	var show domain.Show
	err := row.Scan(&show.ID, &show.MovieID, &show.HallID, &show.StartTime)

	return show, err
}

func (r *ShowRepository) FindByMovieID(ctx context.Context, movieID int64) ([]domain.Show, error) {
	query := `SELECT id, movie_id, hall_id, start_time FROM shows
WHERE movie_id = $1
ORDER BY start_time`

	rows, err := r.db.Query(ctx, query, movieID)

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var shows []domain.Show
	for rows.Next() {
		var show domain.Show
		err = rows.Scan(&show.ID, &show.MovieID, &show.HallID, &show.StartTime)

		if err != nil {
			return nil, err
		}

		shows = append(shows, show)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return shows, nil
}

func (r *ShowRepository) FindByTimeRange(ctx context.Context, from, to time.Time) ([]domain.Show, error) {
	query := `SELECT id, movie_id, hall_id, start_time FROM shows
WHERE start_time >= $1 AND start_time < $2
ORDER BY start_time`

	rows, err := r.db.Query(ctx, query, from, to)

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var shows []domain.Show
	for rows.Next() {
		var show domain.Show
		err = rows.Scan(&show.ID, &show.MovieID, &show.HallID, &show.StartTime)

		if err != nil {
			return nil, err
		}

		shows = append(shows, show)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return shows, nil
}

func (r *ShowRepository) CheckTimeIntersection(ctx context.Context, hallID int64, start, end time.Time) (bool, error) {
	query := `SELECT EXISTS (
SELECT 1 FROM shows sh
JOIN movies m
ON sh.movie_id = m.id
WHERE sh.hall_id = $1 AND (sh.start_time + m.duration) > $2 AND start_time < $3
)`

	row := r.db.QueryRow(ctx, query, hallID, start, end)

	var exists bool
	err := row.Scan(&exists)

	if err != nil {
		return false, err
	}

	return exists, nil
}
