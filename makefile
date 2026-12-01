WEB_DIR = ./web
API_DIR = .
BUILD_DIR = ./build
DEV_WEB_PORT ?= 5173
DEV_COMPOSE_FILE = docker-compose.dev.yml
DEV_POSTGRES_SERVICE = postgres
DEV_CONTROL_SERVICE = control-plane
DEV_DATA_SERVICE = data-plane
DEV_POSTGRES_DB = new-api
DEV_POSTGRES_USER = root
DEV_SQLITE_PATH ?= one-api.db

.PHONY: all build build-control build-data build-web build-all-web start-control start-data start-api dev dev-api dev-api-rebuild dev-web reset-setup test

all: build-all-web start-api

build-web:
	@echo "Building web frontend..."
	@cd $(WEB_DIR) && bun install --frozen-lockfile
	@cd $(WEB_DIR) && DISABLE_ESLINT_PLUGIN='true' VITE_REACT_APP_VERSION=$$(cat ../VERSION) bun run build

build-all-web: build-web

build-control:
	@echo "Building control plane binary..."
	@mkdir -p $(BUILD_DIR)
	@cd $(API_DIR) && GOWORK=off go build -o $(BUILD_DIR)/new-api-control ./cmd/control-plane

build-data:
	@echo "Building data plane binary..."
	@mkdir -p $(BUILD_DIR)
	@cd $(API_DIR) && GOWORK=off go build -o $(BUILD_DIR)/new-api-data ./cmd/data-plane

build: build-control build-data

start-control:
	@echo "Starting control plane dev server..."
	@cd $(API_DIR) && DATA_PLANE_URL=$${DATA_PLANE_URL:-http://127.0.0.1:3001} go run ./cmd/control-plane

start-data:
	@echo "Starting data plane dev server..."
	@cd $(API_DIR) && go run ./cmd/data-plane

start-api:
	@echo "Starting control plane and data plane dev servers..."
	@cd $(API_DIR) && DATA_PLANE_URL=$${DATA_PLANE_URL:-http://127.0.0.1:3001} go run ./cmd/control-plane & \
		go run ./cmd/data-plane & \
		wait

dev-api:
	@echo "Starting api services (docker)..."
	@docker compose -f $(DEV_COMPOSE_FILE) up -d

dev-api-rebuild:
	@echo "Rebuilding and starting api services (docker)..."
	@docker compose -f $(DEV_COMPOSE_FILE) up -d --build $(DEV_CONTROL_SERVICE) $(DEV_DATA_SERVICE)

dev-web:
	@echo "Starting web frontend dev server..."
	@echo "Web frontend: http://localhost:$(DEV_WEB_PORT)"
	@cd $(WEB_DIR) && bun install
	@cd $(WEB_DIR) && bun run dev -- --host 0.0.0.0 --port $(DEV_WEB_PORT)

dev: dev-api dev-web

test:
	@echo "Testing root Go module..."
	@GOWORK=off go test ./...
	@echo "Testing relaykit Go module..."
	@cd relaykit && GOWORK=off go test ./...
	@echo "Testing tokenkit Go module..."
	@cd tokenkit && GOWORK=off go test ./...
	@echo "Testing pluginkit Go module..."
	@cd pluginkit && GOWORK=off go test ./...

reset-setup:
	@echo "Resetting local setup wizard state..."
	@if docker compose -f $(DEV_COMPOSE_FILE) ps --services --status running | grep -qx "$(DEV_POSTGRES_SERVICE)"; then \
		echo "Detected running docker dev PostgreSQL. Removing setup record and root users..."; \
		docker compose -f $(DEV_COMPOSE_FILE) exec -T $(DEV_POSTGRES_SERVICE) \
			psql -U $(DEV_POSTGRES_USER) -d $(DEV_POSTGRES_DB) \
			-c 'DELETE FROM setups;' \
			-c 'DELETE FROM users WHERE role = 100;' \
			-c "DELETE FROM options WHERE key IN ('SelfUseModeEnabled', 'DemoSiteEnabled');"; \
		echo "Restarting docker dev control-plane and data-plane so setup status is recalculated..."; \
		docker compose -f $(DEV_COMPOSE_FILE) restart $(DEV_CONTROL_SERVICE) $(DEV_DATA_SERVICE); \
	elif db_path="$${SQLITE_PATH:-$(DEV_SQLITE_PATH)}"; db_path="$${db_path%%\?*}"; [ -f "$$db_path" ]; then \
		db_path="$${SQLITE_PATH:-$(DEV_SQLITE_PATH)}"; \
		db_path="$${db_path%%\?*}"; \
		echo "Detected local SQLite database: $$db_path"; \
		sqlite3 "$$db_path" \
			"DELETE FROM setups; DELETE FROM users WHERE role = 100; DELETE FROM options WHERE key IN ('SelfUseModeEnabled', 'DemoSiteEnabled');"; \
		echo "SQLite setup state reset. Restart the local api processes before testing the setup wizard."; \
	else \
		echo "No running docker dev PostgreSQL or local SQLite database found."; \
		echo "Start the dev stack with 'make dev-api', or set SQLITE_PATH/DEV_SQLITE_PATH to your local SQLite database."; \
		exit 1; \
	fi
