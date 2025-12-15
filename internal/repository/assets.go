package repository

import (
	"context"
	"database/sql"

	"tranched/internal/model"
	"tranched/internal/service"

	"github.com/google/uuid"
)

type AssetPostgresRepository struct {
	postgresRepo
}

func NewAssetPostgresRepository(db *sql.DB) *AssetPostgresRepository {
	return &AssetPostgresRepository{
		postgresRepo: postgresRepo{db: db},
	}
}

func (r *AssetPostgresRepository) GetByUserID(
	ctx context.Context,
	userID uuid.UUID,
) ([]model.Asset, error) {

	rows, err := r.db.QueryContext(
		ctx,
		`SELECT user_id, asset_type, amount
		 FROM balances
		 WHERE user_id = $1`,
		userID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var assets []model.Asset
	for rows.Next() {
		var a model.Asset
		if err := rows.Scan(&a.UserID, &a.Type, &a.Amount); err != nil {
			return nil, err
		}
		assets = append(assets, a)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	if len(assets) == 0 {
		return nil, service.ErrUserNotFound // For clarafacation: absence of balance rows is treated here as user not found.

	}

	return assets, rows.Err()
}

func (r *AssetPostgresRepository) GetByUserIDAndType(
	ctx context.Context,
	tx service.Tx,
	userID uuid.UUID,
	assetType model.AssetType,
) (model.Asset, error) {

	var a model.Asset

	row := tx.QueryRowContext(
		ctx,
		`SELECT user_id, asset_type, amount
		 FROM balances
		 WHERE user_id = $1 AND asset_type = $2`,
		userID,
		assetType,
	)

	if err := row.Scan(&a.UserID, &a.Type, &a.Amount); err != nil {
		if err == sql.ErrNoRows {
			return model.Asset{}, service.ErrUserNotFound
		}
		return model.Asset{}, err
	}

	return a, nil
}

func (r *AssetPostgresRepository) UpdateAmount(
	ctx context.Context,
	tx service.Tx,
	userID uuid.UUID,
	assetType model.AssetType,
	delta float64,
) error {

	_, err := tx.ExecContext(
		ctx,
		`UPDATE balances
		 SET amount = amount + $1
		 WHERE user_id = $2 AND asset_type = $3`,
		delta,
		userID,
		assetType,
	)

	return err
}
