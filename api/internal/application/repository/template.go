package repository

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/lennonkp/api-docuform/internal/entity"
)

var ErrTemplateNotFound = errors.New("template not found")

type TemplateRepository interface {
	Create(ctx context.Context, template *entity.Template) error
	Update(ctx context.Context, template *entity.Template) (*entity.Template, error)
	FindById(ctx context.Context, userId, id uuid.UUID) (*entity.Template, error)
	FindByUserId(ctx context.Context, userId uuid.UUID) ([]entity.Template, error)
}
