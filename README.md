# Trading API (Golang)

## Overview
A simple REST API for trading EUR/USD assets.
Implemented as part of a backend engineering assignment.

## Architecture
- cmd/api: application entrypoint
- internal/app/api: application wiring
- handler: HTTP layer (auth, validation)
- service: business logic
- repository: PostgreSQL access
- model: domain models

## Authentication
HTTP Basic Auth.
Users are pre-seeded in the database via migrations.

## Running locally
```bash
go run cmd/api
```

## Running with Docker

Run locally with Docker
```bash
docker-compose up -d
```

The API will be available on http://localhost:8083
(Postgres runs inside Docker, exposed internally).


Run migrations 

```bash
docker run --rm \
  --network tranched_default \
  -v "$(pwd)/internal/repository/migrations:/migrations" \
  migrate/migrate \
  -path /migrations \
  -database "postgres://postgres:postgres@db:5432/postgres?sslmode=disable" \
  up
```

## For tests:
```bash
go test -v ./...
```

## Example requests for tests
curl -u bob:password http://localhost:8080/assets
curl -u alice:password http://localhost:8080/assets

For mathcing:

Create a SELL order:
```bash
curl -u alice:password \
  -X POST http://localhost:8083/orders \
  -H "Content-Type: application/json" \
  -d '{
    "side": "SELL",
    "asset_pair": "EUR-USD",
    "quantity": 100,
    "price": 1.1
  }'
```

Create a matching BUY order:

```bash
curl -u bob:password \
  -X POST http://localhost:8083/orders \
  -H "Content-Type: application/json" \
  -d '{
    "side": "BUY",
    "asset_pair": "EUR-USD",
    "quantity": 100,
    "price": 1.1
  }'
```

Both orders will be automatically matched:
order statuses updated to FILLED
balances updated for both users

### Note
Idempotency keys table is included for future extension. It is not wired into handlers as it was not required by the task.
