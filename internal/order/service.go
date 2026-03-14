package order

import (
	"context"
	"time"
)

type Service struct {
	repo Repository
}

func NewService(r Repository) *Service {
	return &Service{repo: r}
}

func (s *Service) UploadOrder(ctx context.Context, userID int64, number string) error {
	if !checkLuhn(number) {
		return ErrInvalidOrderNumber
	}
	o := &Order{
		UserID:     userID,
		Number:     number,
		Status:     StatusNew,
		UploadedAt: time.Now(),
	}
	return s.repo.Upload(ctx, o)
}

func (s *Service) GetOrdersByUserID(ctx context.Context, userID int64) ([]Order, error) {
	return s.repo.GetByUserID(ctx, userID)
}

func (s *Service) GetOrderByOrderNumber(ctx context.Context, orderNumber string) (*Order, error) {
	return s.repo.GetByOrderNumber(ctx, orderNumber)
}

func (s *Service) GetExistingOrder(ctx context.Context, orderNumber string) (*Order, error) {
	return s.repo.GetExistingOrder(ctx, orderNumber)
}

type UploadResult int

const (
	UploadResultNew     UploadResult = 0
	UploadResultExists  UploadResult = 1
	UploadResultAnother UploadResult = 2
)

func (s *Service) UploadOrderWithResult(ctx context.Context, userID int64, number string) (UploadResult, error) {
	if !checkLuhn(number) {
		return -1, ErrInvalidOrderNumber
	}

	existing, err := s.repo.GetExistingOrder(ctx, number)
	if err != nil {
		return -1, err
	}

	if existing != nil {
		if existing.UserID == userID {
			return UploadResultExists, nil
		}
		return UploadResultAnother, ErrOrderUploadByAnotherUser
	}

	o := &Order{
		UserID:     userID,
		Number:     number,
		Status:     StatusNew,
		UploadedAt: time.Now(),
	}

	err = s.repo.Upload(ctx, o)
	if err != nil {
		return -1, err
	}

	return UploadResultNew, nil
}

func (s *Service) GetOrders(ctx context.Context, userID int64) ([]Order, error) {
	orders, err := s.repo.GetByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}

	for i := 0; i < len(orders)/2; i++ {
		j := len(orders) - 1 - i
		orders[i], orders[j] = orders[j], orders[i]
	}

	return orders, nil
}
