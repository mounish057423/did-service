APP_NAME=did-service

.PHONY: run build docker-up docker-down migrate test swagger

run:
	go run ./cmd

build:
	go build -o bin/$(APP_NAME) ./cmd

docker-up:
	docker compose -f docker/docker-compose.yml up --build -d

docker-down:
	docker compose -f docker/docker-compose.yml down

migrate:
	psql "postgres://postgres:postgres@localhost:5432/did_service?sslmode=disable" -f migrations/001_create_did_table.sql

test:
	go test ./...

swagger:
	swag init -g cmd/main.go -o docs
