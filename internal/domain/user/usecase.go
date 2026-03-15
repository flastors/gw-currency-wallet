package user

import (
	"context"
	"crypto/sha256"
	"errors"
	"github.com/flastors/gw-currency-wallet/pkg/logging"

	"golang.org/x/crypto/bcrypt"
)

type usecase struct {
	userRepo  UserRepository
	userToken UserToken
	logger    *logging.Logger
}

func NewUsecase(userRepo UserRepository, userToken UserToken, logger *logging.Logger) *usecase {
	return &usecase{
		userRepo:  userRepo,
		userToken: userToken,
		logger:    logger,
	}
}

func (u *usecase) Register(ctx context.Context, username, email, password string) error {
	passwordHashed, err := hashPassword(password)
	if err != nil {
		return err
	}
	err = u.userRepo.Create(ctx, &User{
		Username: username,
		Email:    email,
		Password: passwordHashed,
	})
	if err != nil {
		// Добавить ошибки уникальности юзернейма и почты
		return err
	}
	return nil
}

func (u *usecase) Login(ctx context.Context, username, password string) (string, error) {
	user, err := u.userRepo.GetByUsername(ctx, username)
	if err != nil {
		return "", err
	}
	err = comparePassword(user.Password, password)
	if err != nil {
		return "", err
	}
	token, err := u.userToken.Generate(user.ID.String())
	if err != nil {
		return "", err
	}
	return token, nil
}

func (u *usecase) ValidateToken(token string) (string, error) {
	userID, err := u.userToken.Parse(token)
	if err != nil {
		return "", err
	}
	return userID, nil
}

func hashPassword(password string) (string, error) {
	sha256Hash := sha256.Sum256([]byte(password))
	bcryptHash, err := bcrypt.GenerateFromPassword(sha256Hash[:], 12)
	if err != nil {
		return "", err
	}
	return string(bcryptHash), nil
}

func comparePassword(hashedPassword, password string) error {
	sha256Hash := sha256.Sum256([]byte(password))
	err := bcrypt.CompareHashAndPassword([]byte(hashedPassword), sha256Hash[:])
	if err != nil {
		if errors.Is(err, bcrypt.ErrMismatchedHashAndPassword) {
			return ErrIncorrectPassword
		}
		return err
	}
	return nil
}
