CONFIG ?= configs/stockpot.yaml

.PHONY: dev run frontend build test test-go test-frontend test-integration migrate db db-stop

dev:
	$(MAKE) -j2 run frontend

run: migrate
	go run ./cmd/stockpot --config $(CONFIG) server

frontend:
	npm run dev

build:
	go build -o bin/stockpot ./cmd/stockpot

test: test-go test-frontend

test-go:
	go test ./...

test-frontend:
	npm test

test-integration: db
	go test -tags integration -count=1 ./test/...

migrate: db
	go run ./cmd/stockpot --config $(CONFIG) migrate

db:
	docker compose up -d --wait postgres

db-stop:
	docker compose down
