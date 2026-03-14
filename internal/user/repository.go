package user

import (
	"context"
)

type Repository interface {
	GetByLogin(ctx context.Context, login string) (*User, error)
	Create(ctx context.Context, user *User) error
}
