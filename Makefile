.PHONY: run test test-race cover build up down tidy

run:
	go run ./cmd/server

test:
	go test ./...

test-race:
	go test -race ./...

cover:
	go test -coverprofile=coverage.out ./...
	go tool cover -func=coverage.out

build:
	CGO_ENABLED=0 go build -o bin/server ./cmd/server

up:
	docker compose up --build

down:
	docker compose down -v

tidy:
	go mod tidy
