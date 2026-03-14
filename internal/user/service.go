package user

import (
	"context"
	"errors"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
	"time"
)

type Service struct {
	repo      Repository
	jwtSecret string
}

func NewUserService(repo Repository, secret string) *Service {
	return &Service{
		repo:      repo,
		jwtSecret: secret,
	}
}

func (s *Service) Register(ctx context.Context, req RegisterRequest) error {

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	user := User{
		Login:        req.Login,
		PasswordHash: string(hash),
	}

	return s.repo.Create(ctx, &user)
}

func (s *Service) Login(ctx context.Context, req LoginRequest) (string, error) {

	if req.Login == "" || req.Password == "" {
		return "", ErrInvalidRequest
	}

	u, err := s.repo.GetByLogin(ctx, req.Login)
	if err != nil {

		if errors.Is(err, ErrInvalidCredentials) {
			return "", ErrInvalidCredentials
		}

		return "", ErrInternal
	}

	err = bcrypt.CompareHashAndPassword(
		[]byte(u.PasswordHash),
		[]byte(req.Password),
	)

	if err != nil {
		return "", ErrInvalidCredentials
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id": u.ID,
		"exp":     time.Now().Add(24 * time.Hour).Unix(),
	})

	tokenString, err := token.SignedString([]byte(s.jwtSecret))
	if err != nil {
		return "", ErrInternal
	}

	return tokenString, nil
}
