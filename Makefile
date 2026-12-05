.PHONY: up down migrate run build vet test api reconcile

up:
	docker compose up -d db

down:
	docker compose down

migrate:
	docker compose run --rm migrate

run:
	go run ./cmd/api

build:
	go build ./...

vet:
	gofmt -l .
	go vet ./...

test:
	REQUIRE_DB=1 go test ./... -count=1

api:
	docker compose --profile app up -d --build api

reconcile:
	docker compose exec -T db psql -U payment_user -d mini_payment < docs/reconcile.sql