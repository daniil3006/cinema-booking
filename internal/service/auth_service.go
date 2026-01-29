package service

import (
	"cinema-booking/internal/auth"
	"cinema-booking/internal/domain"
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"golang.org/x/crypto/bcrypt"
)

type AuthService struct {
	userRepository UserRepository
	jwtManager     *auth.JWTManager
}

func NewAuthService(userRepository UserRepository, jwtManager *auth.JWTManager) *AuthService {
	return &AuthService{userRepository: userRepository, jwtManager: jwtManager}
}

func (s *AuthService) Login(ctx context.Context, email string, password string) (string, error) {
	user, err := s.userRepository.FindByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", domain.ErrUserNotFound
		}
		return "", err
	}

	err = bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password))

	if err != nil {
		return "", domain.ErrIncorrectCredentials
	}

	token, err := s.jwtManager.GenerateJWTToken(user.ID, user.Role)

	return token, err
}

func (s *AuthService) Register(ctx context.Context, email, firstName, lastName, password string) (string, error) {
	passwordHash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)

	if err != nil {
		return "", err
	}

	user := domain.User{
		Email:        email,
		FirstName:    firstName,
		LastName:     lastName,
		Role:         domain.RoleUser,
		PasswordHash: string(passwordHash),
	}

	userID, err := s.userRepository.Create(ctx, user)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) {
			if pgErr.Code == UniqueViolationCode {
				return "", domain.ErrEmailAlreadyExists
			}
		}
		return "", err
	}

	token, err := s.jwtManager.GenerateJWTToken(userID, user.Role)

	return token, err
}
