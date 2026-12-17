include .env

APP_NAME = upstat
DB_TYPE ?= sqlite
ifeq ($(strip $(DB_TYPE)),postgres)
    MIGRATIONS_DIR ?= $(CURDIR)/database/migrations/postgres
    MIGRATION_DRIVER = postgres
    MIGRATION_DSN = $(strip $(POSTGRES_DSN))
else
    MIGRATIONS_DIR ?= $(CURDIR)/database/migrations/sqlite
    MIGRATION_DRIVER = sqlite3
    MIGRATION_DSN = upstat.db
endif

export POSTGRES_DSN

dev:
	air

build:
	go build -o server main.go

clean:
	rm -rf ./server

run: build
	./server

swag:
	go-swagger3 --module-path . --output ./docs/swagger.json --schema-without-pkg

critic:
	gocritic check -enableAll ./...

security:
	gosec ./...

migrate.create:
	@read -p "Enter migration name: " name; \
	goose -dir $(MIGRATIONS_DIR) create $name sql

migrate.up:
	goose -dir $(MIGRATIONS_DIR) $(MIGRATION_DRIVER) "$(MIGRATION_DSN)" up

migrate.down:
	goose -dir $(MIGRATIONS_DIR) $(MIGRATION_DRIVER) "$(MIGRATION_DSN)" down

migrate.reset:
	goose -dir $(MIGRATIONS_DIR) $(MIGRATION_DRIVER) "$(MIGRATION_DSN)" reset
