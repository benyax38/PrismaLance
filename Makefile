# Atajos de desarrollo. Requiere un archivo .env en la raíz (cp .env.example .env).
include .env
export

COMPOSE := docker compose --env-file .env -f infra/docker/docker-compose.yml
LOCAL_DATABASE_URL := postgres://tendersecure_app:$(APP_DB_PASSWORD)@localhost:$(POSTGRES_PORT)/$(POSTGRES_DB)?sslmode=disable
LOCAL_MIGRATION_DATABASE_URL := postgres://$(POSTGRES_USER):$(POSTGRES_PASSWORD)@localhost:$(POSTGRES_PORT)/$(POSTGRES_DB)?sslmode=disable

.PHONY: infra up down logs reset backend-dev frontend-dev sqlc test test-backend test-frontend

infra:          ## Levanta solo PostgreSQL y MinIO (para desarrollo con go run / npm run dev)
	$(COMPOSE) up -d postgres minio

up:             ## Levanta todo el sistema en contenedores
	$(COMPOSE) --profile app up -d --build

down:           ## Detiene los contenedores (conserva los datos)
	$(COMPOSE) --profile app down

logs:           ## Sigue los logs de todos los servicios
	$(COMPOSE) --profile app logs -f

reset:          ## Detiene todo y BORRA los volúmenes (base de datos y documentos)
	$(COMPOSE) --profile app down -v

backend-dev:    ## Corre el backend en el host contra la infraestructura de `make infra`
	cd backend && DATABASE_URL='$(LOCAL_DATABASE_URL)' MIGRATION_DATABASE_URL='$(LOCAL_MIGRATION_DATABASE_URL)' \
		MINIO_ENDPOINT=localhost:$(MINIO_API_PORT) PORT=$(BACKEND_PORT) go run ./cmd/server

frontend-dev:   ## Corre Vite en el host (proxy de /api al backend)
	cd frontend && VITE_API_PROXY=http://localhost:$(BACKEND_PORT) npm run dev

sqlc:           ## Regenera internal/repositories a partir de db/queries y db/migrations
	docker run --rm -u "$$(id -u):$$(id -g)" -v "$$PWD/backend":/src -w /src sqlc/sqlc generate

test: test-backend test-frontend

test-backend:   ## Tests de Go (los de integración levantan PostgreSQL con Testcontainers)
	cd backend && go test ./...

test-frontend:
	cd frontend && npm test
