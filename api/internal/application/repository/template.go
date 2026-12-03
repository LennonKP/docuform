package repository

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/lennonkp/api-docuform/internal/entity"
)

var ErrQuotaExceeded = errors.New("template quota exceeded")

var ErrNotFound = errors.New("record not found")

type TemplateRepository interface {
	Create(ctx context.Context, template *entity.Template) error
	Delete(ctx context.Context, userID, id uuid.UUID) error
	Update(ctx context.Context, userID, id uuid.UUID, template *entity.Template) error
	FindById(ctx context.Context, userID, id uuid.UUID) (*entity.Template, error)
	FindAll(ctx context.Context) ([]entity.Template, error)
	FindByUserId(ctx context.Context, userId uuid.UUID) ([]entity.Template, error)
}
