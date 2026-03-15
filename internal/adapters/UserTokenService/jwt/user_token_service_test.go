package jwt

import (
	"github.com/flastors/gw-currency-wallet/pkg/logging"
	"testing"
	"time"
)

func TestUserTokenService_Generate(t *testing.T) {
	tests := []struct {
		name    string
		userID  string
		wantErr bool
	}{
		{
			name:    "valid user ID",
			userID:  "12345",
			wantErr: false,
		},
		{
			name:    "empty user ID",
			userID:  "",
			wantErr: true,
		},
	}
	logger, err := logging.New("error", "")
	if err != nil {
		t.Fatalf("failed to init logger: %v", err)
	}
	s := New("test", 10*time.Minute, logger)
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			token, err := s.Generate(tt.userID)
			if (err != nil) != tt.wantErr {
				t.Errorf("error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && token == "" {
				t.Error("returned empty token")
			}
		})
	}
}

func TestUserTokenService_Parse(t *testing.T) {
	tests := []struct {
		name    string
		token   string
		wantErr bool
	}{
		{
			name: "valid token",
			token: func() string {
				logger, err := logging.New("error", "")
				if err != nil {
					return ""
				}
				s := New("test", 10*time.Minute, logger)
				token, _ := s.Generate("12345")
				return token
			}(),
			wantErr: false,
		},
		{
			name:    "invalid token",
			token:   "invalid.token.value",
			wantErr: true,
		},
		{
			name:    "invalid token claims",
			token:   "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VyX2lkIjoiMTIzNDUiLCJleHAiOjE3NzIyNzM3NTIsIm5iZiI6MTc3MjI3Mzc1MSwiaWF0IjoxNzcyMjczNzUxfQ.UQC_9YoDC3pRW7pvZmuAzzeO9OgYMEM7g1Yp9V6c77Q",
			wantErr: true,
		},
	}
	logger, err := logging.New("error", "")
	if err != nil {
		t.Fatalf("failed to init logger: %v", err)
	}
	s := New("test", 10*time.Minute, logger)
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := s.Parse(tt.token)
			if (err != nil) != tt.wantErr {
				t.Errorf("error = %v, wantErr %v", err, tt.wantErr)
				return
			}
		})
	}
}
