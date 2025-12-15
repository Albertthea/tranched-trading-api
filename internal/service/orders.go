package service

import (
	"context"
	"errors"
	"time"
	"tranched/internal/model"

	"github.com/google/uuid"
)

type OrderRepository interface {
	Create(ctx context.Context, tx Tx, order *model.Order) error
	GetByUserID(ctx context.Context, userID uuid.UUID) ([]model.Order, error)
	UpdateStatus(ctx context.Context, tx Tx, orderID uuid.UUID, status model.OrderStatus) error
}

type OrderService struct {
	txManager TxManager
	orderRepo OrderRepository
	assetRepo AssetWriteRepository
	matcher   *Matcher
}

func NewOrderService(
	tx TxManager,
	orderRepo OrderRepository,
	assetRepo AssetWriteRepository,
	matcher *Matcher,
) *OrderService {
	return &OrderService{
		txManager: tx,
		orderRepo: orderRepo,
		assetRepo: assetRepo,
		matcher:   matcher,
	}
}

func (s *OrderService) CreateOrder(
	ctx context.Context,
	userID uuid.UUID,
	side model.OrderSide,
	pair model.AssetPair,
	quantity float64,
	price float64,
) (model.Order, error) {

	order := model.Order{
		ID:        uuid.New(),
		UserID:    userID,
		Side:      side,
		Pair:      pair,
		Quantity:  quantity,
		Price:     price,
		Status:    model.StatusPending,
		CreatedAt: time.Now(),
	}

	err := s.txManager.WithinTx(ctx, func(ctx context.Context, tx Tx) error {
		if err := s.checkBalance(ctx, tx, order); err != nil {
			return err
		}
		return s.orderRepo.Create(ctx, tx, &order)
	})
	if err != nil {
		return model.Order{}, err
	}

	if s.matcher == nil {
		return order, nil
	}

	matched := s.matcher.Add(PendingOrder{
		OrderID:  order.ID,
		UserID:   order.UserID,
		Side:     order.Side,
		Pair:     order.Pair,
		Quantity: order.Quantity,
		Price:    order.Price,
	})

	if matched == nil {
		return order, nil
	}

	err = s.txManager.WithinTx(ctx, func(ctx context.Context, tx Tx) error {
		return s.executeMatch(ctx, tx, matched)
	})
	if err != nil {
		return model.Order{}, err
	}

	order.Status = model.StatusFilled
	return order, nil
}

func (s *OrderService) GetOrders(
	ctx context.Context,
	userID uuid.UUID,
) ([]model.Order, error) {
	return s.orderRepo.GetByUserID(ctx, userID)
}

func (s *OrderService) checkBalance(
	ctx context.Context,
	tx Tx,
	order model.Order,
) error {

	switch order.Side {

	case model.SideBuy:
		requiredUSD := order.Quantity * order.Price

		asset, err := s.assetRepo.GetByUserIDAndType(
			ctx,
			tx,
			order.UserID,
			model.AssetUSD,
		)
		if err != nil {
			return err
		}

		if asset.Amount < requiredUSD {
			return errors.New("insufficient USD balance")
		}

	case model.SideSell:
		asset, err := s.assetRepo.GetByUserIDAndType(
			ctx,
			tx,
			order.UserID,
			model.AssetEUR,
		)
		if err != nil {
			return err
		}

		if asset.Amount < order.Quantity {
			return errors.New("insufficient EUR balance")
		}

	default:
		return errors.New("invalid order side")
	}

	return nil
}

func (s *OrderService) executeMatch(
	ctx context.Context,
	tx Tx,
	match *MatchedOrders,
) error {

	buy := match.Buy
	sell := match.Sell

	quantity := buy.Quantity
	amountUSD := quantity * buy.Price

	if err := s.orderRepo.UpdateStatus(
		ctx,
		tx,
		buy.OrderID,
		model.StatusFilled,
	); err != nil {
		return err
	}

	if err := s.orderRepo.UpdateStatus(
		ctx,
		tx,
		sell.OrderID,
		model.StatusFilled,
	); err != nil {
		return err
	}

	if err := s.assetRepo.UpdateAmount(
		ctx,
		tx,
		buy.UserID,
		model.AssetEUR,
		+quantity,
	); err != nil {
		return err
	}

	if err := s.assetRepo.UpdateAmount(
		ctx,
		tx,
		buy.UserID,
		model.AssetUSD,
		-amountUSD,
	); err != nil {
		return err
	}

	if err := s.assetRepo.UpdateAmount(
		ctx,
		tx,
		sell.UserID,
		model.AssetEUR,
		-quantity,
	); err != nil {
		return err
	}

	if err := s.assetRepo.UpdateAmount(
		ctx,
		tx,
		sell.UserID,
		model.AssetUSD,
		+amountUSD,
	); err != nil {
		return err
	}

	return nil
}
