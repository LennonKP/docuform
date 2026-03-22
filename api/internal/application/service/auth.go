package service

import (
	"context"

	"github.com/lennonkp/api-docuform/internal/application/dto"
	"github.com/lennonkp/api-docuform/internal/application/provider"
	"github.com/lennonkp/api-docuform/internal/entity"
)

type AuthService struct {
	userService   *UserService
	tokenProvider provider.TokenProvider
}

func NewAuthService(userService *UserService, tokenProvider provider.TokenProvider) *AuthService {
	return &AuthService{
		userService:   userService,
		tokenProvider: tokenProvider,
	}
}

type AuthResult struct {
	User  *entity.User
	Token string
}

func (s *AuthService) Signup(ctx context.Context, dto *dto.SignupDto) (*AuthResult, error) {
	user, err := s.userService.Signup(ctx, dto)
	if err != nil {
		return nil, err
	}

	token, err := s.tokenProvider.GenerateToken(user.Id, user.Email, user.Name)
	if err != nil {
		return nil, err
	}

	return &AuthResult{User: user, Token: token}, nil
}

func (s *AuthService) Login(ctx context.Context, dto *dto.SigninDto) (*AuthResult, error) {
	user, err := s.userService.Login(ctx, dto)
	if err != nil {
		return nil, err
	}

	token, err := s.tokenProvider.GenerateToken(user.Id, user.Email, user.Name)
	if err != nil {
		return nil, err
	}

	return &AuthResult{User: user, Token: token}, nil
}

func (s *AuthService) ValidateToken(tokenString string) (*provider.TokenClaims, error) {
	return s.tokenProvider.ValidateToken(tokenString)
}
