package postgresql

import (
	"context"
	"errors"
	"github.com/flastors/gw-currency-wallet/internal/domain/user"
	"github.com/flastors/gw-currency-wallet/pkg/logging"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"gorm.io/gorm"
)

type userModel struct {
	ID        uuid.UUID `gorm:"type:uuid;primaryKey;autoIncrement" json:"id"`
	Username  string    `gorm:"not null;unique" json:"username"`
	Email     string    `gorm:"not null;unique" json:"email"`
	Password  string    `gorm:"not null" json:"password"`
	CreatedAt time.Time `gorm:"autoCreateTime" json:"created_at"`
}

func (userModel) TableName() string {
	return "users"
}

type userRepository struct {
	db     *gorm.DB
	logger *logging.Logger
}

func New(db *gorm.DB, logger *logging.Logger) *userRepository {
	return &userRepository{db: db, logger: logger}
}

func (r *userRepository) Create(ctx context.Context, u *user.User) error {
	r.logger.DebugWithReqID(ctx, "Creating user", "username", u.Username, "email", u.Email, "password", u.Password)
	model := &userModel{
		Username: u.Username,
		Email:    u.Email,
		Password: u.Password,
	}
	if err := r.db.WithContext(ctx).Create(model).Error; err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return user.ErrAlreadyExists
		}
		return err
	}
	return nil
}

func (r *userRepository) GetByUsername(ctx context.Context, username string) (*user.User, error) {
	r.logger.DebugWithReqID(ctx, "Getting user by username", "username", username)
	model := &userModel{}
	if err := r.db.WithContext(ctx).Where("username = ?", username).First(model).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, user.ErrNotFound
		}
		return nil, err
	}
	return &user.User{
		ID:        model.ID,
		Username:  model.Username,
		Email:     model.Email,
		Password:  model.Password,
		CreatedAt: model.CreatedAt,
	}, nil
}
