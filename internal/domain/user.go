package domain

import "errors"

type UserID int64

type User struct {
	ID           UserID
	Email        string
	FirstName    string
	LastName     string
	Role         UserRole
	PasswordHash string
}

var ErrEmailAlreadyExists = errors.New("email already exists")
var ErrUserNotFound = errors.New("user not found")
var ErrIncorrectCredentials = errors.New("incorrect credentials")
