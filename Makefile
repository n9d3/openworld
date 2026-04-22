APP_ENV ?= local

.PHONY: infra-up infra-down run-api run-gateway run-worker test migrate-up migrate-down

infra-up:
	docker compose -f deployments/docker/docker-compose.local.yaml up -d

infra-down:
	docker compose -f deployments/docker/docker-compose.local.yaml down -v

run-api:
	APP_ENV=$(APP_ENV) go run ./cmd/api

run-gateway:
	APP_ENV=$(APP_ENV) go run ./cmd/gateway

run-worker:
	APP_ENV=$(APP_ENV) go run ./cmd/worker

migrate-up:
	APP_ENV=$(APP_ENV) go run ./cmd/migrate up

migrate-down:
	APP_ENV=$(APP_ENV) go run ./cmd/migrate down

test:
	APP_ENV=$(APP_ENV) go test ./...