package service

import (
	"context"
	"errors"
	"testing"

	"github.com/lennonkp/api-docuform/internal/application/dto"
	"github.com/lennonkp/api-docuform/internal/entity"
	"golang.org/x/crypto/bcrypt"
)

type userRepositoryStub struct {
	users     map[string]*entity.User
	lookupErr error
}

func newUserRepositoryStub() *userRepositoryStub {
	return &userRepositoryStub{users: make(map[string]*entity.User)}
}

func (r *userRepositoryStub) Create(_ context.Context, user *entity.User) error {
	r.users[user.Email] = user
	return nil
}

func (r *userRepositoryStub) FindByEmail(_ context.Context, email string) (*entity.User, error) {
	if r.lookupErr != nil {
		return nil, r.lookupErr
	}
	return r.users[email], nil
}

func TestSignupStoresPasswordHashAndNormalizesEmail(t *testing.T) {
	repo := newUserRepositoryStub()
	service := NewUserService(repo)
	input := &dto.SignupDto{
		Name:            "  Ada Lovelace ",
		Email:           " ADA@example.com ",
		Password:        "long-password",
		ConfirmPassword: "long-password",
	}

	user, err := service.Signup(context.Background(), input)
	if err != nil {
		t.Fatalf("Signup() error = %v", err)
	}
	if user.Email != "ada@example.com" || user.Name != "Ada Lovelace" {
		t.Fatalf("Signup() returned unnormalized user: %#v", user)
	}
	if user.PasswordHash == input.Password {
		t.Fatal("Signup() stored the raw password")
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(input.Password)); err != nil {
		t.Fatalf("stored hash does not verify password: %v", err)
	}
}

func TestLoginChecksPasswordHash(t *testing.T) {
	repo := newUserRepositoryStub()
	service := NewUserService(repo)
	_, err := service.Signup(context.Background(), &dto.SignupDto{
		Name: "Ada", Email: "ada@example.com", Password: "long-password",
	})
	if err != nil {
		t.Fatalf("Signup() error = %v", err)
	}

	if _, err := service.Login(context.Background(), &dto.SigninDto{Email: "ADA@example.com", Password: "long-password"}); err != nil {
		t.Fatalf("Login() with correct password error = %v", err)
	}
	if _, err := service.Login(context.Background(), &dto.SigninDto{Email: "ada@example.com", Password: "wrong-password"}); !errors.Is(err, ErrInvalidPassword) {
		t.Fatalf("Login() with wrong password error = %v, want %v", err, ErrInvalidPassword)
	}
}

func TestSignupRejectsInvalidInputAndDuplicateEmail(t *testing.T) {
	repo := newUserRepositoryStub()
	service := NewUserService(repo)
	if _, err := service.Signup(context.Background(), &dto.SignupDto{Name: "Ada", Email: "not-an-email", Password: "x"}); !errors.Is(err, ErrInvalidSignup) {
		t.Fatalf("Signup() invalid input error = %v, want %v", err, ErrInvalidSignup)
	}
	input := &dto.SignupDto{Name: "Ada", Email: "ada@example.com", Password: "long-password"}
	if _, err := service.Signup(context.Background(), input); err != nil {
		t.Fatalf("first Signup() error = %v", err)
	}
	if _, err := service.Signup(context.Background(), input); !errors.Is(err, ErrEmailAlreadyInUse) {
		t.Fatalf("duplicate Signup() error = %v, want %v", err, ErrEmailAlreadyInUse)
	}
}

func TestSignupPropagatesLookupErrors(t *testing.T) {
	repo := newUserRepositoryStub()
	repo.lookupErr = errors.New("database unavailable")
	service := NewUserService(repo)
	_, err := service.Signup(context.Background(), &dto.SignupDto{
		Name: "Ada", Email: "ada@example.com", Password: "long-password",
	})
	if !errors.Is(err, repo.lookupErr) {
		t.Fatalf("Signup() error = %v, want database error", err)
	}
}
