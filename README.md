# Ghostrider

Ghostrider is a Go ride-hailing backend. A project made to learn the applications of OOP, concurrency and system design.

## Stack

- Go 1.22+ and `net/http`
- PostgreSQL 16 with `pgx/v5` and raw SQL
- Docker Compose
- Race-enabled Go tests

## Run

```powershell
docker compose up --build
```

The API is available at `http://localhost:8080`. PostgreSQL is available at port `5432`.

For local Go execution:

```powershell
Copy-Item .env.example .env
go mod download
go run ./cmd/server
```

Run migrations with a local `migrate` binary:

```powershell
migrate -path migrations -database "postgres://ghostrider:ghostrider@localhost:5432/ghostrider?sslmode=disable" up
```

## Commands

```powershell
make test
make compose-up
make compose-down
make load-drivers
```

On Windows, run Make commands from PowerShell or Git Bash.

## API

All requests and responses use JSON unless noted.

| Method | Endpoint | Purpose |
|---|---|---|
| GET | `/health` | Database health |
| POST | `/users` | Register a rider or driver |
| PUT | `/drivers/{id}/status` | Go online/offline |
| PUT | `/drivers/{id}/location` | Update driver coordinates |
| POST | `/trips` | Create an idempotent ride request |
| POST | `/trips/{id}/assign` | Assign a driver |
| POST | `/trips/{id}/transition` | Change trip state |
| POST | `/trips/{id}/accept` | Accept an offer |
| POST | `/trips/{id}/reject` | Reject an offer |
| GET | `/trips/history?limit=20&offset=0` | Trip history |
| POST | `/fares/estimate` | Fare estimate |

Pass `X-User-ID` for driver and rider operations. Pass `Idempotency-Key` on `POST /trips`.

Example:

```json
{
  "pickup_lat": -6.20,
  "pickup_lng": 106.80,
  "dropoff_lat": -6.30,
  "dropoff_lng": 106.90
}
```
