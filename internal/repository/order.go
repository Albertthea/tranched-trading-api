package repository

import (
	"context"
	"database/sql"

	"github.com/google/uuid"

	"tranched/internal/model"
	"tranched/internal/service"
)

type OrderPostgresRepository struct {
	postgresRepo
}

func NewOrderPostgresRepository(db *sql.DB) *OrderPostgresRepository {
	return &OrderPostgresRepository{
		postgresRepo{db: db},
	}
}

func (r *OrderPostgresRepository) Create(
	ctx context.Context,
	tx service.Tx,
	order *model.Order,
) error {

	_, err := tx.ExecContext(
		ctx,
		`INSERT INTO orders (
			id, user_id, side, asset_pair, quantity, price, status, created_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`,
		order.ID,
		order.UserID,
		order.Side,
		order.Pair,
		order.Quantity,
		order.Price,
		order.Status,
		order.CreatedAt,
	)

	return err
}

func (r *OrderPostgresRepository) GetByUserID(
	ctx context.Context,
	userID uuid.UUID,
) ([]model.Order, error) {

	rows, err := r.db.QueryContext(
		ctx,
		`SELECT id, user_id, side, asset_pair, quantity, price, status, created_at
		 FROM orders
		 WHERE user_id = $1
		 ORDER BY created_at DESC`,
		userID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var orders []model.Order

	for rows.Next() {
		var o model.Order
		if err := rows.Scan(
			&o.ID,
			&o.UserID,
			&o.Side,
			&o.Pair,
			&o.Quantity,
			&o.Price,
			&o.Status,
			&o.CreatedAt,
		); err != nil {
			return nil, err
		}

		orders = append(orders, o)
	}

	return orders, rows.Err()
}

func (r *OrderPostgresRepository) UpdateStatus(
	ctx context.Context,
	tx service.Tx,
	orderID uuid.UUID,
	status model.OrderStatus,
) error {

	_, err := tx.ExecContext(
		ctx,
		`UPDATE orders
		 SET status = $1
		 WHERE id = $2`,
		status,
		orderID,
	)

	return err
}
