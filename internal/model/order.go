package model

import (
	"fmt"
	"time"

	"github.com/google/uuid"
)

type OrderSide string

const (
	SideBuy  OrderSide = "BUY"
	SideSell OrderSide = "SELL"
)

type OrderStatus string

const (
	StatusPending OrderStatus = "PENDING"
	StatusFilled  OrderStatus = "FILLED"
)

type Order struct {
	ID        uuid.UUID
	UserID    uuid.UUID
	Side      OrderSide
	Pair      AssetPair
	Quantity  float64
	Price     float64
	Status    OrderStatus
	CreatedAt time.Time
}

func (o Order) IsBuy() bool {
	return o.Side == SideBuy
}

func (s OrderSide) Validate() error {
	switch s {
	case SideBuy, SideSell:
		return nil
	default:
		return fmt.Errorf("invalid order side: %s", s)
	}
}
func (p AssetPair) Validate() error {
	switch p {
	case PairEURtoUSD:
		return nil
	default:
		return fmt.Errorf("unsupported asset pair: %s", p)
	}
}
