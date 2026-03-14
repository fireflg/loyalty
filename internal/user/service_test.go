package user_test

import (
	"context"
	"errors"
	"testing"

	"github.com/fireflg/loyalty/internal/user"
	"github.com/fireflg/loyalty/internal/user/mocks"
	"github.com/gojuno/minimock/v3"
	"golang.org/x/crypto/bcrypt"
)

func TestService_Register(t *testing.T) {
	t.Parallel()
	
	mc := minimock.NewController(t)
	repoMock := mocks.NewRepositoryMock(mc)
	svc := user.NewUserService(repoMock, "secret")

	t.Run("success", func(t *testing.T) {
		t.Parallel()
		
		repoMock.CreateMock.Set(func(ctx context.Context, u *user.User) error {
			return nil
		})

		err := svc.Register(context.Background(), user.RegisterRequest{
			Login:    "test",
			Password: "password123",
		})
		if err != nil {
			t.Errorf("unexpected error: %v", err)
		}
	})
}

func TestService_Login_EmptyLogin(t *testing.T) {
	t.Parallel()
	
	mc := minimock.NewController(t)
	repoMock := mocks.NewRepositoryMock(mc)
	svc := user.NewUserService(repoMock, "secret")

	_, err := svc.Login(context.Background(), user.LoginRequest{
		Login:    "",
		Password: "password",
	})
	if !errors.Is(err, user.ErrInvalidRequest) {
		t.Errorf("expected ErrInvalidRequest, got %v", err)
	}
}

func TestService_Login_EmptyPassword(t *testing.T) {
	t.Parallel()
	
	mc := minimock.NewController(t)
	repoMock := mocks.NewRepositoryMock(mc)
	svc := user.NewUserService(repoMock, "secret")

	_, err := svc.Login(context.Background(), user.LoginRequest{
		Login:    "test",
		Password: "",
	})
	if !errors.Is(err, user.ErrInvalidRequest) {
		t.Errorf("expected ErrInvalidRequest, got %v", err)
	}
}

func TestService_Login_UserNotFound(t *testing.T) {
	t.Parallel()
	
	mc := minimock.NewController(t)
	repoMock := mocks.NewRepositoryMock(mc)
	svc := user.NewUserService(repoMock, "secret")

	repoMock.GetByLoginMock.Set(func(ctx context.Context, login string) (*user.User, error) {
		return nil, user.ErrInvalidCredentials
	})

	_, err := svc.Login(context.Background(), user.LoginRequest{
		Login:    "test",
		Password: "password",
	})
	if !errors.Is(err, user.ErrInvalidCredentials) {
		t.Errorf("expected ErrInvalidCredentials, got %v", err)
	}
}

func TestService_Login_Success(t *testing.T) {
	t.Parallel()
	
	mc := minimock.NewController(t)
	repoMock := mocks.NewRepositoryMock(mc)
	svc := user.NewUserService(repoMock, "secret")

	hash, _ := bcrypt.GenerateFromPassword([]byte("password"), bcrypt.DefaultCost)
	repoMock.GetByLoginMock.Set(func(ctx context.Context, login string) (*user.User, error) {
		return &user.User{
			ID:           1,
			Login:        login,
			PasswordHash: string(hash),
		}, nil
	})

	token, err := svc.Login(context.Background(), user.LoginRequest{
		Login:    "test",
		Password: "password",
	})
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if token == "" {
		t.Error("expected token, got empty string")
	}
}

func TestService_Login_WrongPassword(t *testing.T) {
	t.Parallel()
	
	mc := minimock.NewController(t)
	repoMock := mocks.NewRepositoryMock(mc)
	svc := user.NewUserService(repoMock, "secret")

	hash, _ := bcrypt.GenerateFromPassword([]byte("correctpassword"), bcrypt.DefaultCost)
	repoMock.GetByLoginMock.Set(func(ctx context.Context, login string) (*user.User, error) {
		return &user.User{
			ID:           1,
			Login:        login,
			PasswordHash: string(hash),
		}, nil
	})

	_, err := svc.Login(context.Background(), user.LoginRequest{
		Login:    "test",
		Password: "wrongpassword",
	})
	if !errors.Is(err, user.ErrInvalidCredentials) {
		t.Errorf("expected ErrInvalidCredentials, got %v", err)
	}
}