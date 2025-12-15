package service

import (
	"fmt"
	"sync"

	"tranched/internal/model"

	"github.com/google/uuid"
)

type PendingOrder struct {
	OrderID  uuid.UUID
	UserID   uuid.UUID
	Side     model.OrderSide
	Pair     model.AssetPair
	Quantity float64
	Price    float64
}

type MatchedOrders struct {
	Buy  PendingOrder
	Sell PendingOrder
}

type Matcher struct {
	mu     sync.Mutex
	orders map[string][]PendingOrder
}

func NewMatcher() *Matcher {
	return &Matcher{
		orders: make(map[string][]PendingOrder),
	}
}

func (m *Matcher) Add(order PendingOrder) *MatchedOrders {
	m.mu.Lock()
	defer m.mu.Unlock()

	key := m.key(order)
	list := m.orders[key]

	for i, existing := range list {
		if existing.Side != order.Side {
			m.orders[key] = append(list[:i], list[i+1:]...)
			return normalize(existing, order)
		}
	}

	m.orders[key] = append(list, order)
	return nil
}

func (m *Matcher) key(o PendingOrder) string {
	return fmt.Sprintf("%s:%f@%f", o.Pair, o.Quantity, o.Price)
}

func normalize(a, b PendingOrder) *MatchedOrders {
	if a.Side == model.SideBuy {
		return &MatchedOrders{Buy: a, Sell: b}
	}
	return &MatchedOrders{Buy: b, Sell: a}
}
