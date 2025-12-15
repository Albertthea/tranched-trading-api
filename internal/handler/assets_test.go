package handler_test

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
	"tranched/internal/app/api"
)

type assetResponse struct {
	AssetType string  `json:"asset_type"`
	Balance   float64 `json:"balance"`
}

func TestGetAssets_Authorized(t *testing.T) {
	resetBobBalances(t)
	app, err := api.NewApp(
		t.Context(),
		api.Config{
			DBDSN: "postgres://postgres@localhost:5432/postgres?sslmode=disable",
		},
	)
	if err != nil {
		t.Fatalf("failed to create app: %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/assets", nil)
	req.SetBasicAuth("bob", "password")

	rr := httptest.NewRecorder()
	app.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200 OK, got %d: %s", rr.Code, rr.Body.String())
	}

	var got []assetResponse
	if err := json.NewDecoder(rr.Body).Decode(&got); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	expected := []assetResponse{
		{AssetType: "EUR", Balance: 1000},
		{AssetType: "USD", Balance: 1000},
	}

	if !reflect.DeepEqual(got, expected) {
		t.Fatalf("unexpected assets: %+v", got)
	}
}

func TestGetAssets_Unauthorized(t *testing.T) {
	app, err := api.NewApp(
		t.Context(),
		api.Config{
			DBDSN: "postgres://postgres@localhost:5432/postgres?sslmode=disable",
		},
	)
	if err != nil {
		t.Fatalf("failed to create app: %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/assets", nil)

	rr := httptest.NewRecorder()
	app.ServeHTTP(rr, req)

	if rr.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", rr.Code)
	}
}

func resetBobBalances(t *testing.T) {
	t.Helper()

	db, err := sql.Open(
		"postgres",
		"postgres://postgres@localhost:5432/postgres?sslmode=disable",
	)
	if err != nil {
		t.Fatalf("failed to open db: %v", err)
	}
	defer db.Close()

	_, err = db.Exec(`
		UPDATE balances
		SET amount = CASE asset_type
			WHEN 'EUR' THEN 1000
			WHEN 'USD' THEN 1000
		END
		WHERE user_id = '22222222-2222-2222-2222-222222222222'
	`)
	if err != nil {
		t.Fatalf("failed to reset balances: %v", err)
	}
}
