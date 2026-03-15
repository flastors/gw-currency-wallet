package v1

import (
	"errors"
	"github.com/flastors/gw-currency-wallet/internal/controllers/restapi/errs"
	"github.com/flastors/gw-currency-wallet/internal/controllers/restapi/handler"
	"github.com/flastors/gw-currency-wallet/internal/controllers/restapi/middlewares"
	"github.com/flastors/gw-currency-wallet/internal/controllers/restapi/ports"
	"github.com/flastors/gw-currency-wallet/internal/domain/wallet"
	"github.com/flastors/gw-currency-wallet/pkg/logging"
	"net/http"
	"time"

	"github.com/gofiber/fiber/v3"
)

type WalletHandler struct {
	usecase   ports.WalletUsecase
	mwUsecase ports.UserUsecase
	logger    *logging.Logger
}

func NewWalletHandler(usecases ports.Usecases, logger *logging.Logger) handler.Handler {
	return &WalletHandler{
		usecase:   usecases.WalletUsecase,
		mwUsecase: usecases.UserUsecase,
		logger:    logger,
	}
}

func (h *WalletHandler) RegisterRoutes(r fiber.Router) {
	auth := middlewares.Auth(h.mwUsecase)
	r.Get("/balance", auth, h.GetWalletBalance)
	r.Route("/wallet", func(r fiber.Router) {
		r.Use(auth)
		r.Post("/deposit", h.DepositBalance)
		r.Post("/withdraw", h.WithdrawBalance)
	})
	r.Route("/exchange", func(r fiber.Router) {
		r.Use(auth)
		r.Post("/", h.ExchangeCurrency)
		r.Get("/rates", h.ExchangeRates)
	})
}

type GetWalletResponse struct {
	Balance map[string]float32 `json:"balance"`
}

// GetWalletBalance godoc
// @Summary Получить баланс кошелька
// @Tags wallet
// @Security BearerAuth
// @Produce json
// @Success 200 {object} GetWalletResponse
// @Failure 401 {string} string
// @Failure 404 {string} string
// @Failure 500 {string} string
// @Router /v1/balance [get]
func (h *WalletHandler) GetWalletBalance(c fiber.Ctx) error {
	ctx := c.Context()
	h.logger.DebugWithReqID(ctx, "WalletHandler.GetWalletBalance called", "method", c.Method(), "path", c.Path())
	userID, ok := ctx.Value("userID").(string)
	if !ok {
		h.logger.DebugWithReqID(ctx, "invalid user id in context", "user_id", ctx.Value("userID"))
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "Invalid user id",
		})
	}

	balance, err := h.usecase.GetWalletBalance(ctx, userID)
	if err != nil {
		if errors.Is(err, wallet.ErrInvalidUserID) {
			h.logger.WarnWithReqID(ctx, "invalid user id", "user_id", ctx.Value("userID"))
			return c.Status(http.StatusUnauthorized).JSON(fiber.Map{
				"error": "Invalid user id",
			})
		}
		h.logger.Error(ctx, "Failed to retrieve wallet balance", err)
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to retrieve wallet balance",
		})
	}

	res := GetWalletResponse{
		Balance: balance,
	}
	return c.Status(http.StatusOK).JSON(&res)
}

type DepositBalanceRequest struct {
	Amount   float32 `json:"amount"`
	Currency string  `json:"currency"`
}

type DepositBalanceResponse struct {
	Message string             `json:"message"`
	Balance map[string]float32 `json:"balance"`
}

// DepositBalance godoc
// @Summary Пополнить баланс
// @Tags wallet
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param request body DepositBalanceRequest true "Deposit payload"
// @Success 200 {object} DepositBalanceResponse
// @Failure 400 {string} string
// @Failure 401 {string} string
// @Failure 500 {string} string
// @Router /v1/wallet/deposit [post]
func (h *WalletHandler) DepositBalance(c fiber.Ctx) error {
	timestamp := time.Now().Unix()
	ctx := c.Context()
	h.logger.DebugWithReqID(ctx, "WalletHandler.DepositBalance called", "method", c.Method(), "path", c.Path())

	userID, ok := ctx.Value("userID").(string)
	if !ok {
		h.logger.DebugWithReqID(ctx, "invalid user id in context", "user_id", ctx.Value("userID"))
		return c.Status(http.StatusUnauthorized).JSON(fiber.Map{
			"error": "Invalid user id",
		})
	}

	var req DepositBalanceRequest
	binder := c.Bind()
	err := binder.Body(&req)
	if err != nil {
		h.logger.DebugWithReqID(ctx, "invalid request body", "error", err)
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error": errs.ErrInvalidBody,
		})
	}

	balance, err := h.usecase.UpdateWalletBalance(ctx, userID, req.Currency, req.Amount, "DEPOSIT", timestamp)
	if err != nil {
		if errors.Is(err, wallet.ErrInvalidCurrency) || errors.Is(err, wallet.ErrInvalidAmount) {
			h.logger.DebugWithReqID(ctx, "invalid amount or currency", "currency", req.Currency, "amount", req.Amount, "error", err)
			return c.Status(http.StatusBadRequest).JSON(fiber.Map{
				"error": "Invalid amount or currency",
			})
		}
		h.logger.ErrorWithReqID(ctx, "Failed to deposit balance", err)
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to top up account",
		})
	}

	res := DepositBalanceResponse{
		Message: "Account topped up successfully",
		Balance: balance,
	}
	return c.Status(http.StatusOK).JSON(&res)
}

type WithdrawBalanceRequest struct {
	Amount   float32 `json:"amount"`
	Currency string  `json:"currency"`
}

type WithdrawBalanceResponse struct {
	Message string             `json:"message"`
	Balance map[string]float32 `json:"balance"`
}

// WithdrawBalance godoc
// @Summary Снять средства
// @Tags wallet
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param request body WithdrawBalanceRequest true "Withdraw payload"
// @Success 200 {object} WithdrawBalanceResponse
// @Failure 400 {string} string
// @Failure 401 {string} string
// @Failure 500 {string} string
// @Router /v1/wallet/withdraw [post]
func (h *WalletHandler) WithdrawBalance(c fiber.Ctx) error {
	timestamp := time.Now().Unix()
	ctx := c.Context()
	h.logger.DebugWithReqID(ctx, "WalletHandler.WithdrawBalance called", "method", c.Method(), "path", c.Path())

	userID, ok := ctx.Value("userID").(string)
	if !ok {
		return c.Status(http.StatusUnauthorized).JSON(fiber.Map{
			"error": "Invalid user id",
		})
	}

	var req WithdrawBalanceRequest
	binder := c.Bind()
	err := binder.Body(&req)
	if err != nil {
		h.logger.DebugWithReqID(ctx, "invalid request body", "error", err)
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error": errs.ErrInvalidBody,
		})
	}

	balance, err := h.usecase.UpdateWalletBalance(ctx, userID, req.Currency, req.Amount, wallet.OPERATION_TYPE_WITHDRAW, timestamp)
	if err != nil {
		if errors.Is(err, wallet.ErrInvalidCurrency) || errors.Is(err, wallet.ErrInvalidAmount) || errors.Is(err, wallet.ErrInsufficientFunds) {
			h.logger.DebugWithReqID(ctx, "insufficient funds or invalid amount", "currency", req.Currency, "amount", req.Amount, "error", err)
			return c.Status(http.StatusBadRequest).JSON(fiber.Map{
				"error": "Insufficient funds or invalid amount",
			})
		}
		h.logger.Error(ctx, "Failed to withdraw balance", err)
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to withdraw funds",
		})
	}

	res := WithdrawBalanceResponse{
		Message: "Withdrawal successful",
		Balance: balance,
	}
	return c.Status(http.StatusOK).JSON(&res)
}

type ExchangeRatesResponse struct {
	Rates map[string]float32 `json:"rates"`
}

// ExchangeRates godoc
// @Summary Получить курсы валют
// @Tags exchange
// @Security BearerAuth
// @Produce json
// @Success 200 {object} ExchangeRatesResponse
// @Failure 500 {string} string
// @Router /v1/exchange/rates [get]
func (h *WalletHandler) ExchangeRates(c fiber.Ctx) error {
	ctx := c.Context()
	h.logger.DebugWithReqID(ctx, "WalletHandler.ExchangeRates called", "method", c.Method(), "path", c.Path())

	rates, err := h.usecase.GetExchangeRates(ctx)
	if err != nil {
		h.logger.ErrorWithReqID(ctx, "Failed to get exchange rates", err)
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to retrieve exchange rates",
		})
	}
	res := ExchangeRatesResponse{
		Rates: rates,
	}
	return c.Status(http.StatusOK).JSON(&res)
}

type ExchangeCurrencyRequest struct {
	FromCurrency string  `json:"from_currency"`
	ToCurrency   string  `json:"to_currency"`
	Amount       float32 `json:"amount"`
}

type ExchangeCurrencyResponse struct {
	Message         string             `json:"message"`
	ExchangedAmount float32            `json:"exchanged_amount"`
	NewBalance      map[string]float32 `json:"new_balance"`
}

// ExchangeCurrency godoc
// @Summary Обмен валюты
// @Tags exchange
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param request body ExchangeCurrencyRequest true "Exchange payload"
// @Success 200 {object} ExchangeCurrencyResponse
// @Failure 400 {string} string
// @Failure 401 {string} string
// @Failure 500 {string} string
// @Router /v1/exchange/ [post]
func (h *WalletHandler) ExchangeCurrency(c fiber.Ctx) error {
	timestamp := time.Now().Unix()
	ctx := c.Context()
	h.logger.DebugWithReqID(ctx, "WalletHandler.ExchangeCurrency", "method", c.Method(), "path", c.Path())

	userID, ok := ctx.Value("userID").(string)
	if !ok {
		h.logger.DebugWithReqID(ctx, "invalid user id in context", "user_id", ctx.Value("userID"))
		return c.Status(http.StatusUnauthorized).JSON(fiber.Map{
			"error": "Invalid user id",
		})
	}

	var req ExchangeCurrencyRequest
	binder := c.Bind()
	err := binder.Body(&req)
	if err != nil {
		h.logger.DebugWithReqID(ctx, "invalid request body", "error", err)
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error": errs.ErrInvalidBody,
		})
	}

	newBalance, exAmount, err := h.usecase.ExchangeCurrency(ctx, userID, req.FromCurrency, req.ToCurrency, req.Amount, timestamp)
	if err != nil {
		if errors.Is(err, wallet.ErrInvalidCurrency) || errors.Is(err, wallet.ErrInvalidAmount) || errors.Is(err, wallet.ErrInsufficientFunds) {
			h.logger.DebugWithReqID(ctx, "insufficient funds or invalid currencies", "from_currency", req.FromCurrency, "to_currency", req.ToCurrency, "amount", req.Amount, "error", err)
			return c.Status(http.StatusBadRequest).JSON(fiber.Map{
				"error": "Insufficient funds or invalid currencies",
			})
		}
		h.logger.Error(ctx, "Failed to exchange currencies", err)
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to exchange currencies",
		})
	}

	res := ExchangeCurrencyResponse{
		Message:         "Exchange successful",
		ExchangedAmount: exAmount,
		NewBalance:      newBalance,
	}
	return c.Status(http.StatusOK).JSON(&res)
}
