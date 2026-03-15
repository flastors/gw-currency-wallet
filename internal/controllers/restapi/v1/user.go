package v1

import (
	"errors"
	"github.com/flastors/gw-currency-wallet/internal/controllers/restapi/errs"
	"github.com/flastors/gw-currency-wallet/internal/controllers/restapi/handler"
	"github.com/flastors/gw-currency-wallet/internal/controllers/restapi/ports"
	"github.com/flastors/gw-currency-wallet/internal/domain/user"
	"github.com/flastors/gw-currency-wallet/pkg/logging"
	"net/http"

	"github.com/gofiber/fiber/v3"
)

type UserHandler struct {
	usecase ports.UserUsecase
	logger  *logging.Logger
}

func NewUserHandler(usecases ports.Usecases, logger *logging.Logger) handler.Handler {
	return &UserHandler{usecase: usecases.UserUsecase, logger: logger}
}

func (h *UserHandler) RegisterRoutes(r fiber.Router) {
	r.Post("/register", h.Register)
	r.Post("/login", h.Login)
}

type RegisterRequest struct {
	Username string `json:"username"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

type RegisterResponse struct {
	Message string `json:"message"`
}

// Register godoc
// @Summary Регистрация пользователя
// @Tags user
// @Accept json
// @Produce json
// @Param request body RegisterRequest true "Register payload"
// @Success 201 {object} RegisterResponse
// @Failure 400 {string} string
// @Failure 500 {string} string
// @Router /v1/register [post]
func (h *UserHandler) Register(c fiber.Ctx) error {
	ctx := c.Context()
	h.logger.DebugWithReqID(ctx, "UserHandler.Register called", "method", c.Method(), "path", c.Path())

	var req RegisterRequest
	binder := c.Bind()
	err := binder.Body(&req)
	if err != nil {
		h.logger.DebugWithReqID(ctx, "invalid request body", "error", err)
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error": errs.ErrInvalidBody,
		})
	}

	err = h.usecase.Register(ctx, req.Username, req.Email, req.Password)
	if err != nil {
		if errors.Is(err, user.ErrAlreadyExists) {
			h.logger.DebugWithReqID(ctx, "User already exists", "username", req.Username, "email", req.Email, "error", err)
			return c.Status(http.StatusBadRequest).JSON(fiber.Map{
				"error": "Username or email already exists",
			})
		}
		h.logger.ErrorWithReqID(ctx, "Failed to register user", err, "username", req.Username, "email", req.Email)
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to register user",
		})
	}

	res := RegisterResponse{
		Message: "User registered successfully",
	}
	return c.Status(http.StatusCreated).JSON(&res)
}

type LoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type LoginResponse struct {
	Token string `json:"token"`
}

// Login godoc
// @Summary Логин пользователя
// @Tags user
// @Accept json
// @Produce json
// @Param request body LoginRequest true "Login payload"
// @Success 200 {object} LoginResponse
// @Failure 400 {string} string
// @Failure 401 {string} string
// @Failure 500 {string} string
// @Router /v1/login [post]
func (h *UserHandler) Login(c fiber.Ctx) error {
	ctx := c.Context()
	h.logger.DebugWithReqID(ctx, "UserHandler.Login called", "method", c.Method(), "path", c.Path())

	var req LoginRequest
	binder := c.Bind()
	err := binder.Body(&req)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error": errs.ErrInvalidBody,
		})
	}
	token, err := h.usecase.Login(ctx, req.Username, req.Password)
	if err != nil {
		if errors.Is(err, user.ErrNotFound) || errors.Is(err, user.ErrIncorrectPassword) {
			h.logger.DebugWithReqID(ctx, "Incorrect username or password", "username", req.Username, "error", err)
			return c.Status(http.StatusUnauthorized).JSON(fiber.Map{
				"error": "Invalid username or password",
			})
		}
		h.logger.ErrorWithReqID(ctx, "Failed to login", err, "username", req.Username)
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to login",
		})
	}
	res := LoginResponse{Token: token}
	return c.Status(http.StatusOK).JSON(&res)
}
