.PHONY: run run-api run-bot migrate-up migrate-down docker-up docker-down docker-logs

run:
	go run ./cmd/server/main.go

run-api:
	go run ./cmd/api/main.go

run-bot:
	go run ./cmd/bot/main.go

migrate-up:
	migrate -path ./migrations -database "postgres://kuske:secret@127.0.0.1:5433/kuske_dev?sslmode=disable" up

migrate-down:
	migrate -path ./migrations -database "postgres://kuske:secret@127.0.0.1:5433/kuske_dev?sslmode=disable" down 1

docker-up:
	docker compose up -d --build

docker-down:
	docker compose down

docker-logs:
	docker compose logs --tail=80 -f
