package main

import (
	"context"
	"log"
	"net/http"
	"os"

	"tranched/internal/app/api"
)

func main() {
	ctx := context.Background()

	dsn := os.Getenv("DATABASE_DSN")
	if dsn == "" {
		dsn = "postgres://postgres@localhost:5432/postgres?sslmode=disable"
		log.Println("DATABASE_DSN not set, using default local DSN")
	}

	cfg := api.Config{
		DBDSN: dsn,
	}

	app, err := api.NewApp(ctx, cfg)
	if err != nil {
		log.Fatal(err)
	}

	log.Println("listening on :8080")
	if err := http.ListenAndServe(":8080", app); err != nil {
		log.Fatal(err)
	}
}
