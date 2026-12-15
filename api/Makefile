APP_PROFILES ?= local-production
export APP_PROFILES

tidy:
	cd src/adapter && go mod tidy
	cd src/core && go mod tidy
	cd src/migration && go mod tidy
	cd src/rest && go mod tidy

test:
	cd src/core && go test ./...
	cd src/rest && go test ./...

rest:
	cd src/rest && go run main.go

migrate:
	cd src/migration && go run main.go

create-user:
	cd src/migration && go run ./cmd/create-user -username "$(USERNAME)"

MIGRATION_DIR=src/migration/migrations
TIMESTAMP=$(shell date +%Y%m%d%H%M)

migration:
	@read -p "Enter migration description (e.g., create_users_table): " desc; \
	echo "-- Migration: $${desc}" > $(MIGRATION_DIR)/$(TIMESTAMP)_$${desc}.up.sql; \
	echo "Created migration: $(MIGRATION_DIR)/$(TIMESTAMP)_$${desc}.up.sql"

.PHONY: tidy test rest migrate create-user migration
