package service_test

import (
	"context"
	"database/sql"
	"testing"

	"github.com/google/uuid"
	_ "github.com/lib/pq"

	"tranched/internal/model"
	"tranched/internal/repository"
	"tranched/internal/service"
)

// Note: in production there should be mocks
func TestOrderService_CreateOrder_Buy_OK(t *testing.T) {
	ctx := context.Background()

	db, err := sql.Open(
		"postgres",
		"postgres://postgres@localhost:5432/postgres?sslmode=disable",
	)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })

	txManager := service.NewSQLTxManager(db)

	orderRepo := repository.NewOrderPostgresRepository(db)
	assetRepo := repository.NewAssetPostgresRepository(db)

	svc := service.NewOrderService(
		txManager,
		orderRepo,
		assetRepo,
		nil, // matcher disabled for now
	)

	userID := uuid.MustParse("22222222-2222-2222-2222-222222222222") // for bob

	_, err = db.Exec(`DELETE FROM orders WHERE user_id = $1`, userID)
	if err != nil {
		t.Fatal(err)
	}

	order, err := svc.CreateOrder(
		ctx,
		userID,
		model.SideBuy,
		model.PairEURtoUSD,
		100,
		1.0,
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if order.Status != model.StatusPending {
		t.Fatalf("expected PENDING, got %s", order.Status)
	}

	if order.UserID != userID {
		t.Fatalf("unexpected user_id: %s", order.UserID)
	}

	if order.Quantity != 100 {
		t.Fatalf("unexpected quantity: %f", order.Quantity)
	}

	if order.Price != 1.0 {
		t.Fatalf("unexpected price: %f", order.Price)
	}
}

func TestOrderService_CreateOrder_Buy_InsufficientUSD(t *testing.T) {
	ctx := context.Background()

	db, _ := sql.Open("postgres", "postgres://postgres@localhost:5432/postgres?sslmode=disable")
	t.Cleanup(func() { _ = db.Close() })

	txManager := service.NewSQLTxManager(db)
	orderRepo := repository.NewOrderPostgresRepository(db)
	assetRepo := repository.NewAssetPostgresRepository(db)

	svc := service.NewOrderService(txManager, orderRepo, assetRepo, nil)

	userID := uuid.MustParse("22222222-2222-2222-2222-222222222222") // for bob

	_, err := svc.CreateOrder(
		ctx,
		userID,
		model.SideBuy,
		model.PairEURtoUSD,
		10_000,
		10.0,
	)

	if err == nil {
		t.Fatalf("expected insufficient USD error")
	}
}

func TestOrderService_CreateOrder_Sell_InsufficientEUR(t *testing.T) {
	ctx := context.Background()

	db, _ := sql.Open("postgres", "postgres://postgres@localhost:5432/postgres?sslmode=disable")
	t.Cleanup(func() { _ = db.Close() })

	txManager := service.NewSQLTxManager(db)
	orderRepo := repository.NewOrderPostgresRepository(db)
	assetRepo := repository.NewAssetPostgresRepository(db)

	svc := service.NewOrderService(txManager, orderRepo, assetRepo, nil)

	userID := uuid.MustParse("22222222-2222-2222-2222-222222222222") // for bob

	_, err := svc.CreateOrder(
		ctx,
		userID,
		model.SideSell,
		model.PairEURtoUSD,
		10_000,
		1.0,
	)

	if err == nil {
		t.Fatalf("expected insufficient EUR error")
	}
}
