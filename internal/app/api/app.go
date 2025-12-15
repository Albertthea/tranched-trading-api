package api

import (
	"context"
	"database/sql"
	"net/http"

	_ "github.com/lib/pq"

	"tranched/internal/handler"
	"tranched/internal/repository"
	"tranched/internal/service"
)

type Config struct {
	DBDSN string
}

func NewApp(ctx context.Context, cfg Config) (http.Handler, error) {
	// DB
	db, err := sql.Open("postgres", cfg.DBDSN)
	if err != nil {
		return nil, err
	}

	// In production, the database connection pool should be closed
	// with SIGTERM/SIGINT. For this task,
	// the process runs until exit, so I omit explicit db.Close().

	if err := db.PingContext(ctx); err != nil {
		return nil, err
	}

	// Repositories
	assetRepo := repository.NewAssetPostgresRepository(db)
	userRepo := repository.NewUserPostgresRepository(db)
	orderRepo := repository.NewOrderPostgresRepository(db)

	// Infrastructure
	txManager := service.NewSQLTxManager(db)
	matcher := service.NewMatcher()

	// Services
	assetService := service.NewAssetService(assetRepo)
	authService := service.NewAuthService(userRepo)
	orderService := service.NewOrderService(
		txManager,
		orderRepo,
		assetRepo,
		matcher,
	)

	// Handlers
	assetHandler := handler.NewAssetHandler(assetService)
	orderHandler := handler.NewOrderHandler(orderService)

	// Router
	mux := http.NewServeMux()

	mux.HandleFunc("/assets", assetHandler.GetAssets)
	mux.HandleFunc("/orders", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPost:
			orderHandler.CreateOrder(w, r)
		case http.MethodGet:
			orderHandler.GetOrders(w, r)
		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	})

	// Middleware (auth, logging)
	handlerWithMiddleware := handler.AuthMiddleware(authService)(mux)

	return handlerWithMiddleware, nil
}
