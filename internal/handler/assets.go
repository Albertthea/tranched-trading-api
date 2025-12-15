package handler

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"tranched/internal/model"
	"tranched/internal/service"

	"github.com/google/uuid"
)

type assetResponse struct {
	AssetType string  `json:"asset_type"`
	Balance   float64 `json:"balance"`
}

type AssetService interface {
	GetAssets(ctx context.Context, userID uuid.UUID) ([]model.Asset, error)
}

type AssetHandler struct {
	service AssetService
}

func NewAssetHandler(s AssetService) *AssetHandler {
	return &AssetHandler{service: s}
}

func (h *AssetHandler) GetAssets(w http.ResponseWriter, r *http.Request) {
	userID, ok := UserIDFromContext(r.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	assets, err := h.service.GetAssets(r.Context(), userID)
	if err != nil {
		// auth middleware and GetAssets call are not within single transaction
		// user could have been deleted in-between
		if errors.Is(err, service.ErrUserNotFound) {
			http.Error(w, "user not found", http.StatusNotFound)
			return
		}

		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	resp := make([]assetResponse, 0, len(assets))
	for _, a := range assets {
		resp = append(resp, assetResponse{
			AssetType: string(a.Type),
			Balance:   a.Amount,
		})
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}
