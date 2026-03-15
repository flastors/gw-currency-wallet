package user

import (
	"context"
	"errors"
)

var (
	ErrIncorrectPassword = errors.New("incorrect password")
	ErrAlreadyExists     = errors.New("already exists")
	ErrNotFound          = errors.New("not found")
)

type UserRepository interface {
	Create(ctx context.Context, user *User) error
	GetByUsername(ctx context.Context, username string) (*User, error)
}

type UserToken interface {
	Generate(userID string) (string, error)
	Parse(token string) (string, error)
}
