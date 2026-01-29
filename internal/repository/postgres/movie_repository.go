package postgres

import (
	"cinema-booking/internal/domain"
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

type MovieRepository struct {
	db *pgxpool.Pool
}

func NewMovieRepository(db *pgxpool.Pool) *MovieRepository {
	return &MovieRepository{db: db}
}

func (r *MovieRepository) Create(ctx context.Context, movie domain.Movie) (int64, error) {
	query := `INSERT INTO movies (title, age_limit, duration, description)
VALUES ($1, $2, $3, $4)
RETURNING id`

	row := r.db.QueryRow(ctx, query, movie.Title, movie.AgeLimit, movie.Duration, movie.Description)

	var movieID int64
	err := row.Scan(&movieID)

	return movieID, err
}

func (r *MovieRepository) FindByID(ctx context.Context, movieID int64) (domain.Movie, error) {
	query := `SELECT id, title, age_limit, duration, description FROM movies
WHERE id = $1`

	row := r.db.QueryRow(ctx, query, movieID)

	var movie domain.Movie
	err := row.Scan(&movie.ID, &movie.Title, &movie.AgeLimit, &movie.Duration, &movie.Description)

	return movie, err
}
