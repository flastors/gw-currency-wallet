package jwt

import (
	"context"
	"errors"
	"github.com/flastors/gw-currency-wallet/pkg/logging"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type tokenClaims struct {
	UserID string `json:"user_id"`
	jwt.RegisteredClaims
}

type userTokenService struct {
	secretKey    []byte
	lifeDuration time.Duration
	logger       *logging.Logger
}

func New(secretKey string, lifeDuration time.Duration, logger *logging.Logger) *userTokenService {
	return &userTokenService{
		secretKey:    []byte(secretKey),
		lifeDuration: lifeDuration,
		logger:       logger,
	}

}

func (s *userTokenService) Generate(userID string) (string, error) {
	s.logger.DebugWithReqID(context.Background(), "Generating new token", "userID", userID)
	if userID == "" {
		return "", errors.New("user ID cannot be empty")
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, &tokenClaims{
		userID,
		jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(s.lifeDuration)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			NotBefore: jwt.NewNumericDate(time.Now()),
		},
	})
	return token.SignedString(s.secretKey)
}

func (s *userTokenService) Parse(token string) (string, error) {
	s.logger.DebugWithReqID(context.Background(), "Parsing token", "token", token)
	t, err := jwt.ParseWithClaims(token, &tokenClaims{}, func(token *jwt.Token) (interface{}, error) {
		return s.secretKey, nil
	})
	if err != nil {
		return "", err
	} else if claims, ok := t.Claims.(*tokenClaims); ok && t.Valid {
		return claims.UserID, nil
	} else {
		return "", errors.New("invalid token claims")
	}
}
