package service

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/lennonkp/api-docuform/internal/application/dto"
	"github.com/lennonkp/api-docuform/internal/application/repository"
	"github.com/lennonkp/api-docuform/internal/entity"
)

type TemplateService struct {
	templateRepo repository.TemplateRepository
}

func NewTemplateService(templateRepo repository.TemplateRepository) *TemplateService {
	return &TemplateService{templateRepo: templateRepo}
}

func (s *TemplateService) CreateTemplate(ctx context.Context, userId uuid.UUID, dto *dto.CreateTemplateDto) (*entity.Template, error) {
	now := time.Now()
	template := entity.Template{
		Id:        uuid.New(),
		UserId:    userId,
		Name:      dto.Name,
		Html:      dto.Html,
		Json:      dto.Json,
		CreatedAt: now,
		UpdatedAt: now,
	}
	if err := s.templateRepo.Create(ctx, &template); err != nil {
		return nil, err
	}
	return &template, nil
}

func (s *TemplateService) UpdateTemplate(ctx context.Context, userId, id uuid.UUID, dto *dto.UpdateTemplateDto) (*entity.Template, error) {
	return s.templateRepo.Update(ctx, &entity.Template{
		Id:        id,
		UserId:    userId,
		Name:      dto.Name,
		Html:      dto.Html,
		Json:      dto.Json,
		UpdatedAt: time.Now(),
	})
}

func (s *TemplateService) FindById(ctx context.Context, userId, id uuid.UUID) (*entity.Template, error) {
	return s.templateRepo.FindById(ctx, userId, id)
}

func (s *TemplateService) FindByUserId(ctx context.Context, userId uuid.UUID) ([]entity.Template, error) {
	templates, err := s.templateRepo.FindByUserId(ctx, userId)
	if err != nil {
		return nil, err
	}
	return templates, nil
}
