package ports

import "context"

type UserUsecase interface {
	Register(ctx context.Context, username, email, password string) error
	Login(ctx context.Context, username, password string) (string, error)
	ValidateToken(token string) (string, error)
}
