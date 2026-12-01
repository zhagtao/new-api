WEB_DIR = ./web
API_DIR = .
BUILD_DIR = ./build
DEV_WEB_PORT ?= 5173
COMPOSE ?= DOCKER_BUILDKIT=1 COMPOSE_DOCKER_CLI_BUILD=1 docker compose
COMPOSE_FILE ?= docker-compose.yml
DEV_COMPOSE_FILE = docker-compose.dev.yml
APP_SERVICES = web control-plane data-plane
SERVICE ?=
LOG_TAIL ?= 200
DEV_POSTGRES_SERVICE = postgres
DEV_CONTROL_SERVICE = control-plane
DEV_DATA_SERVICE = data-plane
DEV_POSTGRES_DB = new-api
DEV_POSTGRES_USER = root
DEV_SQLITE_PATH ?= one-api.db

.PHONY: help all build build-control build-data build-web build-all-web start-control start-data start-api \
	dev dev-api dev-api-rebuild dev-web reset-setup test \
	compose-build compose-build-nc compose-up compose-up-build compose-rebuild compose-down compose-down-v \
	compose-start compose-stop compose-restart compose-ps compose-logs compose-pull compose-config \
	dev-build dev-up dev-up-build dev-rebuild dev-down dev-down-v dev-restart dev-ps dev-logs

help:
	@echo "Usage: make <target> [SERVICE=<name>] [COMPOSE_FILE=<file>]"
	@echo ""
	@echo "Docker Compose (default: $(COMPOSE_FILE)):"
	@echo "  compose-build      Build images (optional: SERVICE=web|control-plane|data-plane)"
	@echo "  compose-build-nc   Build images without cache"
	@echo "  compose-up         Start services in background"
	@echo "  compose-up-build   Build and start services in background"
	@echo "  compose-rebuild    Rebuild and force-recreate app services (or SERVICE=...)"
	@echo "  compose-down       Stop and remove containers"
	@echo "  compose-down-v     Stop and remove containers and volumes"
	@echo "  compose-start      Start stopped containers"
	@echo "  compose-stop       Stop running containers"
	@echo "  compose-restart    Restart containers"
	@echo "  compose-ps         Show container status"
	@echo "  compose-logs       Follow container logs (LOG_TAIL=$(LOG_TAIL))"
	@echo "  compose-pull       Pull upstream images"
	@echo "  compose-config     Validate and print compose configuration"
	@echo ""
	@echo "Docker Compose Dev ($(DEV_COMPOSE_FILE)):"
	@echo "  dev-build          Build dev images (optional: SERVICE=...)"
	@echo "  dev-up             Start dev stack in background"
	@echo "  dev-up-build       Build and start dev stack in background"
	@echo "  dev-rebuild        Rebuild and restart dev app services (or SERVICE=...)"
	@echo "  dev-down           Stop and remove dev containers"
	@echo "  dev-down-v         Stop and remove dev containers and volumes"
	@echo "  dev-restart        Restart dev containers"
	@echo "  dev-ps             Show dev container status"
	@echo "  dev-logs           Follow dev container logs"
	@echo ""
	@echo "Local Build & Dev:"
	@echo "  build              Build local control-plane & data-plane binaries"
	@echo "  build-web          Build frontend bundle"
	@echo "  dev                Start dev docker stack + local frontend dev server"
	@echo "  dev-api            Start dev docker stack"
	@echo "  dev-api-rebuild    Rebuild and restart dev control-plane & data-plane"
	@echo "  dev-web            Start local frontend dev server (port $(DEV_WEB_PORT))"
	@echo "  reset-setup        Reset local setup wizard state"
	@echo "  test               Run Go tests across all modules"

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
	@$(COMPOSE) -f $(DEV_COMPOSE_FILE) up -d

dev-api-rebuild:
	@echo "Rebuilding and starting api services (docker)..."
	@$(COMPOSE) -f $(DEV_COMPOSE_FILE) up -d --build $(DEV_CONTROL_SERVICE) $(DEV_DATA_SERVICE)

dev-build:
	@echo "Building dev services ($(DEV_COMPOSE_FILE))..."
	@$(COMPOSE) -f $(DEV_COMPOSE_FILE) build $(SERVICE)

dev-up:
	@echo "Starting dev stack ($(DEV_COMPOSE_FILE))..."
	@$(COMPOSE) -f $(DEV_COMPOSE_FILE) up -d $(SERVICE)

dev-up-build:
	@echo "Building and starting dev stack ($(DEV_COMPOSE_FILE))..."
	@$(COMPOSE) -f $(DEV_COMPOSE_FILE) up -d --build $(SERVICE)

dev-rebuild:
	@echo "Rebuilding and starting dev services ($(DEV_COMPOSE_FILE))..."
	@$(COMPOSE) -f $(DEV_COMPOSE_FILE) up -d --build --force-recreate $(or $(SERVICE),$(APP_SERVICES))

dev-down:
	@echo "Stopping dev stack ($(DEV_COMPOSE_FILE))..."
	@$(COMPOSE) -f $(DEV_COMPOSE_FILE) down

dev-down-v:
	@echo "Stopping dev stack and removing volumes ($(DEV_COMPOSE_FILE))..."
	@$(COMPOSE) -f $(DEV_COMPOSE_FILE) down -v

dev-restart:
	@echo "Restarting dev services ($(DEV_COMPOSE_FILE))..."
	@$(COMPOSE) -f $(DEV_COMPOSE_FILE) restart $(SERVICE)

dev-ps:
	@$(COMPOSE) -f $(DEV_COMPOSE_FILE) ps

dev-logs:
	@$(COMPOSE) -f $(DEV_COMPOSE_FILE) logs -f --tail=$(LOG_TAIL) $(SERVICE)

compose-build:
	@echo "Building compose services ($(COMPOSE_FILE))..."
	@$(COMPOSE) -f $(COMPOSE_FILE) build $(SERVICE)

compose-build-nc:
	@echo "Building compose services without cache ($(COMPOSE_FILE))..."
	@$(COMPOSE) -f $(COMPOSE_FILE) build --no-cache $(SERVICE)

compose-up:
	@echo "Starting compose stack ($(COMPOSE_FILE))..."
	@$(COMPOSE) -f $(COMPOSE_FILE) up -d $(SERVICE)

compose-up-build:
	@echo "Building and starting compose stack ($(COMPOSE_FILE))..."
	@$(COMPOSE) -f $(COMPOSE_FILE) up -d --build $(SERVICE)

compose-rebuild:
	@echo "Rebuilding and recreating compose services ($(COMPOSE_FILE))..."
	@$(COMPOSE) -f $(COMPOSE_FILE) up -d --build --force-recreate $(or $(SERVICE),$(APP_SERVICES))

compose-down:
	@echo "Stopping compose stack ($(COMPOSE_FILE))..."
	@$(COMPOSE) -f $(COMPOSE_FILE) down

compose-down-v:
	@echo "Stopping compose stack and removing volumes ($(COMPOSE_FILE))..."
	@$(COMPOSE) -f $(COMPOSE_FILE) down -v

compose-start:
	@$(COMPOSE) -f $(COMPOSE_FILE) start $(SERVICE)

compose-stop:
	@$(COMPOSE) -f $(COMPOSE_FILE) stop $(SERVICE)

compose-restart:
	@$(COMPOSE) -f $(COMPOSE_FILE) restart $(SERVICE)

compose-ps:
	@$(COMPOSE) -f $(COMPOSE_FILE) ps

compose-logs:
	@$(COMPOSE) -f $(COMPOSE_FILE) logs -f --tail=$(LOG_TAIL) $(SERVICE)

compose-pull:
	@$(COMPOSE) -f $(COMPOSE_FILE) pull $(SERVICE)

compose-config:
	@$(COMPOSE) -f $(COMPOSE_FILE) config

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
