CONFIG ?= configs/stockpot.yaml
GOLANGCI_LINT = go tool -modfile=tools/go.mod golangci-lint

.PHONY: dev run frontend build test test-go test-frontend test-integration lint lint-go lint-frontend fmt fmt-go fmt-frontend hooks migrate db db-stop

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

lint: lint-go lint-frontend

lint-go:
	$(GOLANGCI_LINT) run ./...

lint-frontend:
	npm run lint

fmt: fmt-go fmt-frontend

fmt-go:
	$(GOLANGCI_LINT) fmt ./...

fmt-frontend:
	npm run format

hooks:
	git config core.hooksPath .githooks

migrate: db
	go run ./cmd/stockpot --config $(CONFIG) migrate

db:
	docker compose up -d --wait postgres

db-stop:
	docker compose down
