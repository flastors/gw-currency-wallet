package user

import (
	"context"
	"errors"
	"github.com/flastors/gw-currency-wallet/pkg/logging"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type userRepoMock struct{ mock.Mock }

type userTokenMock struct{ mock.Mock }

func (m *userRepoMock) Create(ctx context.Context, user *User) error {
	args := m.Called(ctx, user)
	return args.Error(0)
}

func (m *userRepoMock) GetByUsername(ctx context.Context, username string) (*User, error) {
	args := m.Called(ctx, username)
	u, _ := args.Get(0).(*User)
	return u, args.Error(1)
}

func (m *userTokenMock) Generate(userID string) (string, error) {
	args := m.Called(userID)
	tok, _ := args.Get(0).(string)
	return tok, args.Error(1)
}

func (m *userTokenMock) Parse(token string) (string, error) {
	args := m.Called(token)
	uid, _ := args.Get(0).(string)
	return uid, args.Error(1)
}

func TestRegister_createsUser(t *testing.T) {
	ctx := context.Background()
	repo := new(userRepoMock)
	token := new(userTokenMock)
	logger, _ := logging.New("error", "")

	repo.On("Create", mock.Anything, mock.MatchedBy(func(u *User) bool {
		return u.Username == "john" && u.Email == "john@example.com" && u.Password != "" && u.Password != "pass"
	})).Return(nil)

	uc := NewUsecase(repo, token, logger)
	err := uc.Register(ctx, "john", "john@example.com", "pass")

	assert.NoError(t, err)
	repo.AssertExpectations(t)
}

func TestRegister_returnsRepositoryError(t *testing.T) {
	ctx := context.Background()
	repo := new(userRepoMock)
	token := new(userTokenMock)
	logger, _ := logging.New("error", "")

	repo.On("Create", mock.Anything, mock.Anything).Return(ErrAlreadyExists)

	uc := NewUsecase(repo, token, logger)
	err := uc.Register(ctx, "john", "john@example.com", "pass")

	assert.ErrorIs(t, err, ErrAlreadyExists)
}

func TestLogin_returnsErrorWhenUserNotFound(t *testing.T) {
	ctx := context.Background()
	repo := new(userRepoMock)
	token := new(userTokenMock)
	logger, _ := logging.New("error", "")

	repo.On("GetByUsername", ctx, "john").Return((*User)(nil), ErrNotFound)

	uc := NewUsecase(repo, token, logger)
	got, err := uc.Login(ctx, "john", "pass")

	assert.Empty(t, got)
	assert.ErrorIs(t, err, ErrNotFound)
}

func TestLogin_returnsErrorWhenPasswordIncorrect(t *testing.T) {
	ctx := context.Background()
	repo := new(userRepoMock)
	token := new(userTokenMock)
	logger, _ := logging.New("error", "")

	hashed, err := hashPassword("correct")
	if err != nil {
		t.Fatalf("hashPassword failed: %v", err)
	}
	repo.On("GetByUsername", ctx, "john").Return(&User{ID: uuid.New(), Username: "john", Password: hashed}, nil)

	uc := NewUsecase(repo, token, logger)
	got, err := uc.Login(ctx, "john", "wrong")

	assert.Empty(t, got)
	assert.Error(t, err)
	assert.Equal(t, ErrIncorrectPassword.Error(), err.Error())
}

func TestLogin_returnsErrorWhenTokenGenerationFails(t *testing.T) {
	ctx := context.Background()
	repo := new(userRepoMock)
	token := new(userTokenMock)
	logger, _ := logging.New("error", "")

	id := uuid.New()
	hashed, err := hashPassword("pass")
	if err != nil {
		t.Fatalf("hashPassword failed: %v", err)
	}
	repo.On("GetByUsername", ctx, "john").Return(&User{ID: id, Username: "john", Password: hashed}, nil)
	token.On("Generate", id.String()).Return("", errors.New("gen failed"))

	uc := NewUsecase(repo, token, logger)
	got, err := uc.Login(ctx, "john", "pass")

	assert.Empty(t, got)
	assert.Error(t, err)
}

func TestLogin_returnsTokenOnSuccess(t *testing.T) {
	ctx := context.Background()
	repo := new(userRepoMock)
	token := new(userTokenMock)
	logger, _ := logging.New("error", "")

	id := uuid.New()
	hashed, err := hashPassword("pass")
	if err != nil {
		t.Fatalf("hashPassword failed: %v", err)
	}
	repo.On("GetByUsername", ctx, "john").Return(&User{ID: id, Username: "john", Password: hashed}, nil)
	token.On("Generate", id.String()).Return("jwt-token", nil)

	uc := NewUsecase(repo, token, logger)
	got, err := uc.Login(ctx, "john", "pass")

	assert.NoError(t, err)
	assert.Equal(t, "jwt-token", got)
	repo.AssertExpectations(t)
	token.AssertExpectations(t)
}

func TestValidateToken_returnsParsedUserID(t *testing.T) {
	token := new(userTokenMock)
	repo := new(userRepoMock)
	logger, _ := logging.New("error", "")

	token.On("Parse", "jwt").Return("user-123", nil)

	uc := NewUsecase(repo, token, logger)
	uid, err := uc.ValidateToken("jwt")

	assert.NoError(t, err)
	assert.Equal(t, "user-123", uid)
	token.AssertExpectations(t)
}

func TestValidateToken_returnsErrorWhenParseFails(t *testing.T) {
	token := new(userTokenMock)
	repo := new(userRepoMock)
	logger, _ := logging.New("error", "")

	token.On("Parse", "bad").Return("", errors.New("parse failed"))

	uc := NewUsecase(repo, token, logger)
	uid, err := uc.ValidateToken("bad")

	assert.Empty(t, uid)
	assert.Error(t, err)
}
