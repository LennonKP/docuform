package repository

import (
	"context"
	"errors"

	"github.com/lennonkp/api-docuform/internal/entity"
)

var ErrEmailAlreadyInUse = errors.New("email already in use")

type UserRepository interface {
	Create(ctx context.Context, user *entity.User) error
	FindByEmail(ctx context.Context, email string) (*entity.User, error)
}
