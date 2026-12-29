COMPOSE = docker compose -f deploy/docker-compose.yml

.PHONY: install dev-sqlite dev-full build test migrate seed-admin smoke-sqlite smoke-full down

install:
	$(COMPOSE) --profile sqlite --profile full --profile test build

dev-sqlite:
	$(COMPOSE) --profile sqlite up --build

dev-full:
	$(COMPOSE) --profile full up --build

build:
	$(COMPOSE) --profile sqlite --profile full --profile test build

test:
	$(COMPOSE) --profile test run --rm backend go test ./...
	$(COMPOSE) --profile test run --rm frontend npm run build

migrate:
	$(COMPOSE) --profile test run --rm backend go run ./cmd/migrate up

seed-admin:
	$(COMPOSE) --profile sqlite run --rm -e ADMIN_EMAIL -e ADMIN_USERNAME -e ADMIN_DISPLAY_NAME -e ADMIN_PASSWORD --entrypoint /app/seed-admin api-sqlite

smoke-sqlite:
	$(COMPOSE) --profile sqlite up -d
	$(COMPOSE) --profile sqlite run --rm -e ADMIN_EMAIL=admin@example.com -e ADMIN_USERNAME=platform_admin -e ADMIN_DISPLAY_NAME=Platform -e ADMIN_PASSWORD=correct-horse-battery --entrypoint /app/seed-admin api-sqlite
	$(COMPOSE) --profile sqlite --profile smoke run --rm smoke

smoke-full:
	$(COMPOSE) --profile full up -d
	$(COMPOSE) --profile full run --rm -e ADMIN_EMAIL=admin@example.com -e ADMIN_USERNAME=platform_admin -e ADMIN_DISPLAY_NAME=Platform -e ADMIN_PASSWORD=correct-horse-battery --entrypoint /app/seed-admin api-full
	SMOKE_STORAGE_DRIVER=minio $(COMPOSE) --profile full --profile smoke run --rm smoke

down:
	$(COMPOSE) --profile sqlite --profile full --profile test --profile smoke down -v --remove-orphans
