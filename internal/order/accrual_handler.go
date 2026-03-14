package order

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
)

type AccrualResponse struct {
	Order   string  `json:"order"`
	Status  string  `json:"status"`
	Accrual float64 `json:"accrual,omitempty"`
}

const (
	AccrualStatusRegistered = "REGISTERED"
	AccrualStatusProcessing = "PROCESSING"
	AccrualStatusInvalid    = "INVALID"
	AccrualStatusProcessed  = "PROCESSED"
)

type AccrualHandler struct {
	service *Service
}

func NewAccrualHandler(svc *Service) *AccrualHandler {
	return &AccrualHandler{service: svc}
}

func (h *AccrualHandler) GetAccrual(w http.ResponseWriter, r *http.Request) {
	orderNumber := chi.URLParam(r, "number")

	if orderNumber == "" {
		http.Error(w, "order number is required", http.StatusBadRequest)
		return
	}

	// Проверяем, зарегистрирован ли заказ в нашей системе
	order, err := h.service.GetOrderByOrderNumber(r.Context(), orderNumber)
	if err != nil {
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	// Если заказ не найден в нашей системе
	if order == nil {
		w.WriteHeader(http.StatusNoContent)
		return
	}

	resp := AccrualResponse{
		Order:   order.Number,
		Status:  string(order.Status),
		Accrual: order.Accrual,
	}

	if order.Accrual > 0 {
		resp.Accrual = order.Accrual
	} else {
		resp.Accrual = 0
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

func SetupAccrualRoutes(r chi.Router, h *AccrualHandler) {
	r.Get("/api/orders/{number}", h.GetAccrual)
}
