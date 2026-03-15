package middlewares

import (
	"context"
	"errors"
	"github.com/flastors/gw-currency-wallet/internal/controllers/restapi/ports"
	"io"
	"net/http"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/stretchr/testify/mock"
)

type userUsecaseMock struct{ mock.Mock }

func (m *userUsecaseMock) Register(ctx context.Context, username, email, password string) error {
	args := m.Called(ctx, username, email, password)
	return args.Error(0)
}

func (m *userUsecaseMock) Login(ctx context.Context, username, password string) (string, error) {
	args := m.Called(ctx, username, password)
	token, _ := args.Get(0).(string)
	return token, args.Error(1)
}

func (m *userUsecaseMock) ValidateToken(token string) (string, error) {
	args := m.Called(token)
	userID, _ := args.Get(0).(string)
	return userID, args.Error(1)
}

var _ ports.UserUsecase = (*userUsecaseMock)(nil)

func TestAuth_HeaderTokenMissing(t *testing.T) {
	uc := new(userUsecaseMock)
	app := fiber.New()
	app.Use(Auth(uc))
	app.Get("/", func(c fiber.Ctx) error {
		return c.SendStatus(http.StatusOK)
	})

	req, _ := http.NewRequest(http.MethodGet, "/", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("app.Test error: %v", err)
	}
	defer func() { _ = resp.Body.Close() }()
	_, _ = io.ReadAll(resp.Body)

	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", resp.StatusCode)
	}
}

func TestAuth_HeaderInvalidFormat(t *testing.T) {
	uc := new(userUsecaseMock)
	app := fiber.New()
	app.Use(Auth(uc))
	app.Get("/", func(c fiber.Ctx) error {
		return c.SendStatus(http.StatusOK)
	})

	req, _ := http.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Authorization", "Token abc")

	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("app.Test error: %v", err)
	}
	defer func() { _ = resp.Body.Close() }()
	_, _ = io.ReadAll(resp.Body)

	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", resp.StatusCode)
	}
}

func TestAuth_ValidateTokenFails(t *testing.T) {
	uc := new(userUsecaseMock)
	uc.On("ValidateToken", "abc").Return("", errors.New("invalid")).Once()

	app := fiber.New()
	app.Use(Auth(uc))
	app.Get("/", func(c fiber.Ctx) error {
		return c.SendStatus(http.StatusOK)
	})

	req, _ := http.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Authorization", "Bearer abc")

	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("app.Test error: %v", err)
	}
	defer func() { _ = resp.Body.Close() }()
	_, _ = io.ReadAll(resp.Body)

	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", resp.StatusCode)
	}
	uc.AssertExpectations(t)
}

func TestAuth_TokenValid(t *testing.T) {
	uc := new(userUsecaseMock)
	uc.On("ValidateToken", "abc").Return("user-1", nil).Once()

	app := fiber.New()
	app.Use(Auth(uc))
	app.Get("/", func(c fiber.Ctx) error {
		uid, ok := c.Context().Value("userID").(string)
		if !ok || uid != "user-1" {
			return c.SendStatus(http.StatusInternalServerError)
		}
		return c.SendStatus(http.StatusOK)
	})

	req, _ := http.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Authorization", "Bearer abc")

	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("app.Test error: %v", err)
	}
	defer func() { _ = resp.Body.Close() }()
	_, _ = io.ReadAll(resp.Body)

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}
	uc.AssertExpectations(t)
}
