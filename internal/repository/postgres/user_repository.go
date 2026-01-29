package postgres

import (
	"cinema-booking/internal/domain"
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type UserRepository struct {
	db *pgxpool.Pool
}

func NewUserRepository(db *pgxpool.Pool) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) Create(ctx context.Context, user domain.User) (domain.UserID, error) {
	query := `INSERT INTO users (email, first_name, last_name, role, password_hash)
VALUES ($1, $2, $3, $4, $5)
RETURNING id`

	row := r.db.QueryRow(ctx, query, user.Email, user.FirstName, user.LastName, user.Role, user.PasswordHash)

	var userID domain.UserID
	err := row.Scan(&userID)

	return userID, err
}

func (r *UserRepository) FindByID(ctx context.Context, userID domain.UserID) (domain.User, error) {
	query := `SELECT id, email, first_name, last_name, role, password_hash FROM users
WHERE id = $1`

	row := r.db.QueryRow(ctx, query, userID)

	var user domain.User
	err := row.Scan(&user.ID, &user.Email, &user.FirstName, &user.LastName, &user.Role, &user.PasswordHash)

	return user, err
}

func (r *UserRepository) FindByEmail(ctx context.Context, email string) (domain.User, error) {
	query := `SELECT id, email, first_name, last_name, role, password_hash FROM users
WHERE email = $1`

	row := r.db.QueryRow(ctx, query, email)

	var user domain.User
	err := row.Scan(&user.ID, &user.Email, &user.FirstName, &user.LastName, &user.Role, &user.PasswordHash)

	return user, err
}

func (r *UserRepository) UpdatePassword(ctx context.Context, userID domain.UserID, passwordHash string) error {
	query := `UPDATE users
SET password_hash = $1
WHERE id = $2`

	conn, err := r.db.Exec(ctx, query, passwordHash, userID)

	if err != nil {
		return err
	}

	if conn.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}

	return nil
}
