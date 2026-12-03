CONFIG ?= configs/stockpot.yaml

.PHONY: dev run frontend build migrate db db-stop

dev:
	$(MAKE) -j2 run frontend

run: migrate
	go run ./cmd/stockpot --config $(CONFIG) server

frontend:
	npm run dev

build:
	go build -o bin/stockpot ./cmd/stockpot

migrate: db
	go run ./cmd/stockpot --config $(CONFIG) migrate

db:
	docker compose up -d --wait postgres

db-stop:
	docker compose down
