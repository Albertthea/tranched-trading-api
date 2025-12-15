package service

import (
	"context"

	"github.com/google/uuid"

	"tranched/internal/model"
)

type AssetRepository interface {
	GetByUserID(ctx context.Context, userID uuid.UUID) ([]model.Asset, error)
}

type AssetWriteRepository interface {
	GetByUserIDAndType(
		ctx context.Context,
		tx Tx,
		userID uuid.UUID,
		asset model.AssetType,
	) (model.Asset, error)

	UpdateAmount(
		ctx context.Context,
		tx Tx,
		userID uuid.UUID,
		asset model.AssetType,
		delta float64,
	) error
}

type AssetService struct {
	repo AssetRepository
}

func NewAssetService(repo AssetRepository) *AssetService {
	return &AssetService{repo: repo}
}

func (s *AssetService) GetAssets(
	ctx context.Context,
	userID uuid.UUID,
) ([]model.Asset, error) {
	return s.repo.GetByUserID(ctx, userID)
}
