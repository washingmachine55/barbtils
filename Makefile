GOOSE_DRIVER := postgres
GOOSE_MIGRATION_DIR := ./database/migrations

# Read DB_URL from the app config so migrations do not depend on the app compiling.
# Override with: DB_URL=postgres://... make migrate up
DB_URL ?= $(shell awk -F'"' '/^[[:space:]]*DB_URL/ {print $$2; exit}' $(HOME)/.config/barbtils/config.toml)

# Extract everything after the first target word as arguments
ARGS := $(wordlist 2,$(words $(MAKECMDGOALS)),$(MAKECMDGOALS))

# Turn arguments into dummy targets so Make doesn't throw a "No rule to make target" error
$(eval $(ARGS):;@:)

.PHONY: migrate sqlc build vet test check tidy genKey add-git-hooks

migrate:
	go tool goose $(GOOSE_DRIVER) "$(DB_URL)" -dir $(GOOSE_MIGRATION_DIR) $(ARGS)

sqlc:
	sqlc generate

vet:
	go vet ./...

test:
	go test ./...

tidy:
	go mod tidy

genKey:
	sh ./internal/genKey.sh

build:
	go build -ldflags="-X 'main.Version=$(git describe --tags --always)' -X 'main.Commit=$(git rev-parse --short HEAD)' -X 'main.BuildDate=$(date -u +%Y-%m-%dT%H:%M:%SZ)'" -o barbtils .

add-git-hooks:
	git config core.hooksPath .githooks


check: sqlc vet build test
