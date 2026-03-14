package order_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/fireflg/loyalty/internal/order"
	"github.com/fireflg/loyalty/internal/order/mocks"
	"github.com/gojuno/minimock/v3"
)

func TestService_UploadOrder(t *testing.T) {
	t.Parallel()
	
	mc := minimock.NewController(t)
	repoMock := mocks.NewRepositoryMock(mc)
	svc := order.NewService(repoMock)

	t.Run("success", func(t *testing.T) {
		t.Parallel()
		
		repoMock.UploadMock.Set(func(ctx context.Context, o *order.Order) error {
			return nil
		})

		err := svc.UploadOrder(context.Background(), 1, "12345678903")
		if err != nil {
			t.Errorf("unexpected error: %v", err)
		}
	})
}

func TestService_UploadOrderWithResult_ValidNewOrder(t *testing.T) {
	t.Parallel()
	
	mc := minimock.NewController(t)
	repoMock := mocks.NewRepositoryMock(mc)
	svc := order.NewService(repoMock)

	repoMock.GetExistingOrderMock.Set(func(ctx context.Context, orderNumber string) (*order.Order, error) {
		return nil, nil
	})
	repoMock.UploadMock.Set(func(ctx context.Context, o *order.Order) error {
		return nil
	})

	result, err := svc.UploadOrderWithResult(context.Background(), 1, "12345678903")
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if result != order.UploadResultNew {
		t.Errorf("expected UploadResultNew, got %v", result)
	}
}

func TestService_UploadOrderWithResult_InvalidLuhn(t *testing.T) {
	t.Parallel()
	
	mc := minimock.NewController(t)
	repoMock := mocks.NewRepositoryMock(mc)
	svc := order.NewService(repoMock)

	result, err := svc.UploadOrderWithResult(context.Background(), 1, "12345678901")
	if err == nil {
		t.Error("expected error, got nil")
	}
	if result != -1 {
		t.Errorf("expected -1, got %v", result)
	}
}

func TestService_UploadOrderWithResult_SameUser(t *testing.T) {
	t.Parallel()
	
	mc := minimock.NewController(t)
	repoMock := mocks.NewRepositoryMock(mc)
	svc := order.NewService(repoMock)

	repoMock.GetExistingOrderMock.Set(func(ctx context.Context, orderNumber string) (*order.Order, error) {
		return &order.Order{UserID: 1}, nil
	})

	result, err := svc.UploadOrderWithResult(context.Background(), 1, "12345678903")
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if result != order.UploadResultExists {
		t.Errorf("expected UploadResultExists, got %v", result)
	}
}

func TestService_UploadOrderWithResult_OtherUser(t *testing.T) {
	t.Parallel()
	
	mc := minimock.NewController(t)
	repoMock := mocks.NewRepositoryMock(mc)
	svc := order.NewService(repoMock)

	repoMock.GetExistingOrderMock.Set(func(ctx context.Context, orderNumber string) (*order.Order, error) {
		return &order.Order{UserID: 2}, nil
	})

	result, err := svc.UploadOrderWithResult(context.Background(), 1, "12345678903")
	// Код возвращает UploadResultAnother (2) с ошибкой
	if !errors.Is(err, order.ErrOrderUploadByAnotherUser) {
		t.Errorf("expected ErrOrderUploadByAnotherUser, got %v", err)
	}
	if result != order.UploadResultAnother {
		t.Errorf("expected UploadResultAnother (2), got %v", result)
	}
}

func TestService_GetOrders(t *testing.T) {
	t.Parallel()
	
	mc := minimock.NewController(t)
	repoMock := mocks.NewRepositoryMock(mc)
	svc := order.NewService(repoMock)

	now := time.Now()
	repoMock.GetByUserIDMock.Set(func(ctx context.Context, userID int64) ([]order.Order, error) {
		return []order.Order{
			{Number: "111", Status: order.StatusNew, UploadedAt: now.Add(-1 * time.Hour)},
			{Number: "222", Status: order.StatusProcessed, UploadedAt: now},
		}, nil
	})

	orders, err := svc.GetOrders(context.Background(), 1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(orders) != 2 {
		t.Errorf("expected 2 orders, got %d", len(orders))
	}

	if orders[0].Number != "222" {
		t.Errorf("expected first order 222, got %s", orders[0].Number)
	}
	if orders[1].Number != "111" {
		t.Errorf("expected second order 111, got %s", orders[1].Number)
	}
}

func TestService_GetOrderByOrderNumber(t *testing.T) {
	t.Parallel()
	
	mc := minimock.NewController(t)
	repoMock := mocks.NewRepositoryMock(mc)
	svc := order.NewService(repoMock)

	expectedOrder := &order.Order{
		ID:     1,
		Number: "12345678903",
		Status: order.StatusProcessed,
		Accrual: 500.0,
	}

	repoMock.GetByOrderNumberMock.Set(func(ctx context.Context, orderNumber string) (*order.Order, error) {
		return expectedOrder, nil
	})

	ord, err := svc.GetOrderByOrderNumber(context.Background(), "12345678903")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if ord == nil {
		t.Fatal("expected order, got nil")
	}

	if ord.Number != "12345678903" {
		t.Errorf("expected order number 12345678903, got %s", ord.Number)
	}

	if ord.Accrual != 500.0 {
		t.Errorf("expected accrual 500.0, got %f", ord.Accrual)
	}
}

func TestService_GetExistingOrder(t *testing.T) {
	t.Parallel()
	
	mc := minimock.NewController(t)
	repoMock := mocks.NewRepositoryMock(mc)
	svc := order.NewService(repoMock)

	expectedOrder := &order.Order{
		ID:     1,
		Number: "12345678903",
	}

	repoMock.GetExistingOrderMock.Set(func(ctx context.Context, orderNumber string) (*order.Order, error) {
		return expectedOrder, nil
	})

	ord, err := svc.GetExistingOrder(context.Background(), "12345678903")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if ord == nil {
		t.Fatal("expected order, got nil")
	}

	if ord.Number != "12345678903" {
		t.Errorf("expected order number 12345678903, got %s", ord.Number)
	}
}