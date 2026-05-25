.PHONY: docker-up docker-down docker-logs migrate migrate-down tidy

# Читаем переменные из .env для команд migrate
include .env
export

COMPOSE        = docker compose
MIGRATE_IMAGE  = migrate/migrate:v4.18.1
NETWORK        = sharex_default
MIGRATIONS_DIR = $(PWD)/migrations
DB_URL         = postgresql://$(POSTGRES_USER):$(POSTGRES_PASSWORD)@localhost:5432/$(POSTGRES_DB)?sslmode=disable

## docker-up: собрать образы и запустить всё окружение
docker-up:
	$(COMPOSE) up --build -d
	@echo "✓ ShareX запущен на http://localhost:8080"

## docker-down: остановить контейнеры и удалить сети
docker-down:
	$(COMPOSE) down

## docker-logs: следить за логами (Ctrl+C для выхода)
docker-logs:
	$(COMPOSE) logs -f

## migrate: накатить все pending-миграции (запускает контейнер migrate против локального порта 5432)
migrate:
	docker run --rm \
		-v $(MIGRATIONS_DIR):/migrations \
		$(MIGRATE_IMAGE) \
		-path /migrations \
		-database "$(DB_URL)" \
		up

## migrate-down: откатить последнюю миграцию
migrate-down:
	docker run --rm \
		-v $(MIGRATIONS_DIR):/migrations \
		$(MIGRATE_IMAGE) \
		-path /migrations \
		-database "$(DB_URL)" \
		down 1

## tidy: обновить go.sum
tidy:
	go mod tidy
