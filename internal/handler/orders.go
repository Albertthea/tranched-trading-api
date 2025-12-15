package handler

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"tranched/internal/model"
	"tranched/internal/service"

	"github.com/google/uuid"
)

type OrderService interface {
	CreateOrder(
		ctx context.Context,
		userID uuid.UUID,
		side model.OrderSide,
		pair model.AssetPair,
		quantity float64,
		price float64,
	) (model.Order, error)

	GetOrders(
		ctx context.Context,
		userID uuid.UUID,
	) ([]model.Order, error)
}

type createOrderRequest struct {
	Side      string  `json:"side"`
	AssetPair string  `json:"asset_pair"`
	Quantity  float64 `json:"quantity"`
	Price     float64 `json:"price"`
}

type orderResponse struct {
	ID        string  `json:"id"`
	Side      string  `json:"side"`
	AssetPair string  `json:"asset_pair"`
	Quantity  float64 `json:"quantity"`
	Price     float64 `json:"price"`
	Status    string  `json:"status"`
	CreatedAt string  `json:"created_at"`
}

type OrderHandler struct {
	service OrderService
}

func NewOrderHandler(s OrderService) *OrderHandler {
	return &OrderHandler{service: s}
}

func (h *OrderHandler) CreateOrder(w http.ResponseWriter, r *http.Request) {
	userID, ok := UserIDFromContext(r.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	defer r.Body.Close()
	var req createOrderRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}

	side := model.OrderSide(req.Side)
	pair := model.AssetPair(req.AssetPair)

	if err := side.Validate(); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if err := pair.Validate(); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if req.Quantity <= 0 || req.Price <= 0 {
		http.Error(w, "quantity and price must be positive", http.StatusBadRequest)
		return
	}

	order, err := h.service.CreateOrder(
		r.Context(),
		userID,
		side,
		pair,
		req.Quantity,
		req.Price,
	)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrInsufficientBalance):
			http.Error(w, err.Error(), http.StatusPreconditionFailed)
		default:
			http.Error(w, "internal error", http.StatusInternalServerError)
		}
		return
	}

	resp := toOrderResponse(order)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(resp)
}

func (h *OrderHandler) GetOrders(w http.ResponseWriter, r *http.Request) {
	userID, ok := UserIDFromContext(r.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	orders, err := h.service.GetOrders(r.Context(), userID)
	if err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	resp := make([]orderResponse, 0, len(orders))
	for _, o := range orders {
		resp = append(resp, toOrderResponse(o))
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

func toOrderResponse(o model.Order) orderResponse {
	return orderResponse{
		ID:        o.ID.String(),
		Side:      string(o.Side),
		AssetPair: string(o.Pair),
		Quantity:  o.Quantity,
		Price:     o.Price,
		Status:    string(o.Status),
		CreatedAt: o.CreatedAt.Format(time.RFC3339),
	}
}
