.PHONY: run test migrate-up migrate-down compose-up compose-down load-drivers

run:
	go run ./cmd/server

test:
	go test -race ./...

migrate-up:
	migrate -path migrations -database "$$DATABASE_URL" up

migrate-down:
	migrate -path migrations -database "$$DATABASE_URL" down 1

compose-up:
	docker compose up --build

compose-down:
	docker compose down

load-drivers:
	powershell -NoProfile -ExecutionPolicy Bypass -File scripts/load_drivers.ps1
