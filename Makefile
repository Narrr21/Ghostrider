.PHONY: run test migrate-up migrate-down compose-up compose-down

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
