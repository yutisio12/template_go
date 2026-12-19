BIN_DIR := .bin
SQLC := $(BIN_DIR)/sqlc
MIGRATE := $(BIN_DIR)/migrate
SWAG := $(BIN_DIR)/swag

DATABASE_URL ?= postgres://postgres:postgres@localhost:5432/template_go?sslmode=disable

.PHONY: help tools build run test fmt fmt-check vet lint sqlc migrate-up migrate-down migration swagger docker-up docker-down clean

help: ## Tampilkan daftar target
	@grep -hE '^[a-zA-Z_-]+:.*?## ' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-16s\033[0m %s\n", $$1, $$2}'

tools: ## Install tool dev (sqlc, migrate, swag) ke .bin
	@mkdir -p $(BIN_DIR)
	GOBIN=$(CURDIR)/$(BIN_DIR) go install github.com/sqlc-dev/sqlc/cmd/sqlc@v1.31.1
	GOBIN=$(CURDIR)/$(BIN_DIR) go install -tags postgres github.com/golang-migrate/migrate/v4/cmd/migrate@v4.20.1
	GOBIN=$(CURDIR)/$(BIN_DIR) go install github.com/swaggo/swag/cmd/swag@v1.16.6

build: ## Build binary API ke .bin/api
	@mkdir -p $(BIN_DIR)
	go build -o $(BIN_DIR)/api ./cmd/api

run: ## Jalankan API dari source
	go run ./cmd/api

test: ## Jalankan seluruh test
	go test ./... -count=1

fmt: ## Format kode Go
	gofmt -w .

fmt-check: ## Cek format tanpa mengubah file
	@files=$$(gofmt -l .); if [ -n "$$files" ]; then echo "Unformatted files:"; echo "$$files"; exit 1; fi

vet: ## Jalankan go vet
	go vet ./...

lint: fmt-check vet ## Cek format + vet

sqlc: ## Generate kode DB dari queries/*.sql
	$(SQLC) generate

migrate-up: ## Terapkan semua migrasi
	$(MIGRATE) -path migrations -database "$(DATABASE_URL)" up

migrate-down: ## Rollback 1 migrasi terakhir
	$(MIGRATE) -path migrations -database "$(DATABASE_URL)" down 1

migration: ## Buat file migrasi baru: make migration name=nama_migrasi
	$(MIGRATE) create -ext sql -dir migrations -seq $(name)

swagger: ## Generate dokumentasi Swagger (spec JSON/YAML)
	$(SWAG) init --generalInfo cmd/api/main.go --output docs --parseDependency --outputTypes json,yaml

docker-up: ## Jalankan Postgres (+ Redis dengan profile redis)
	docker compose --profile redis up -d

docker-down: ## Hentikan container
	docker compose down

clean: ## Hapus binary hasil build
	rm -rf $(BIN_DIR)
