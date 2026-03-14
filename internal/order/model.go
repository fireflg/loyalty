package order

import (
	"errors"
	"time"
)

type Status string

const (
	StatusNew        Status = "NEW"
	StatusProcessing Status = "PROCESSING"
	StatusInvalid    Status = "INVALID"
	StatusProcessed  Status = "PROCESSED"
)

var (
	ErrInvalidOrderNumber       = errors.New("invalid number")
	ErrOrderUploadByAnotherUser = errors.New("order upload by another user")
)

type Order struct {
	ID         int64
	UserID     int64
	Number     string
	Status     Status
	Accrual    float64
	UploadedAt time.Time
}
