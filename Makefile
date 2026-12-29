COMPOSE = docker compose -f deploy/docker-compose.yml

.PHONY: install dev-sqlite dev-full build test migrate smoke-sqlite smoke-full down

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

smoke-sqlite:
	$(COMPOSE) --profile sqlite --profile smoke run --rm smoke "curl --retry 30 --retry-delay 2 --retry-connrefused -fsS http://api:8080/healthz && curl -fsS http://api:8080/readyz && curl -fsS http://api:8080/api/v1/system/status"

smoke-full:
	$(COMPOSE) --profile full --profile smoke run --rm smoke "curl --retry 30 --retry-delay 2 --retry-connrefused -fsS http://api:8080/healthz && curl -fsS http://api:8080/readyz && curl -fsS http://api:8080/api/v1/system/status"

down:
	$(COMPOSE) --profile sqlite --profile full --profile test --profile smoke down -v --remove-orphans
