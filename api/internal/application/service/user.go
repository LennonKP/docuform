package service

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/lennonkp/api-docuform/internal/application/dto"
	"github.com/lennonkp/api-docuform/internal/application/repository"
	"github.com/lennonkp/api-docuform/internal/entity"
)

var (
	ErrUserNotFound      = errors.New("user not found")
	ErrInvalidPassword   = errors.New("invalid password")
	ErrEmailAlreadyInUse = errors.New("email already in use")
)

type UserService struct {
	userRepo repository.UserRepository
}

func NewUserService(userRepo repository.UserRepository) *UserService {
	return &UserService{userRepo: userRepo}
}

func (s *UserService) Signup(ctx context.Context, dto *dto.SignupDto) (*entity.User, error) {
	existing, _ := s.userRepo.FindByEmail(ctx, dto.Email)
	if existing != nil {
		return nil, ErrEmailAlreadyInUse
	}

	user := entity.User{
		Id:       uuid.New(),
		Name:     dto.Name,
		Email:    dto.Email,
		Password: dto.Password,
	}

	if err := s.userRepo.Create(ctx, &user); err != nil {
		return nil, err
	}

	return &user, nil
}

func (s *UserService) Login(ctx context.Context, dto *dto.SigninDto) (*entity.User, error) {
	user, err := s.userRepo.FindByEmail(ctx, dto.Email)
	if err != nil || user == nil {
		return nil, ErrUserNotFound
	}

	if user.Password != dto.Password {
		return nil, ErrInvalidPassword
	}

	return user, nil
}
