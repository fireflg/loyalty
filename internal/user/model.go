package user

import "errors"

var (
	ErrInvalidRequest     = errors.New("invalid request")
	ErrLoginTaken         = errors.New("login already taken")
	ErrInternal           = errors.New("internal error")
	ErrInvalidCredentials = errors.New("invalid login or password")
)

type User struct {
	ID           int64  `json:"id"`
	Login        string `json:"login"`
	PasswordHash string `json:"-"`
}

type LoginRequest struct {
	Login    string `json:"login"`
	Password string `json:"password"`
}

type RegisterRequest struct {
	Login    string `json:"login"`
	Password string `json:"password"`
}
