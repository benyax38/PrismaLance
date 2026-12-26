# Atajos de desarrollo. Requiere un archivo .env en la raíz (cp .env.example .env).
include .env
export

COMPOSE := docker compose --env-file .env -f infra/dev/docker-compose.yml
LOCAL_DATABASE_URL := postgres://tendersecure_app:$(APP_DB_PASSWORD)@localhost:$(POSTGRES_PORT)/$(POSTGRES_DB)?sslmode=disable
LOCAL_MIGRATION_DATABASE_URL := postgres://$(POSTGRES_USER):$(POSTGRES_PASSWORD)@localhost:$(POSTGRES_PORT)/$(POSTGRES_DB)?sslmode=disable

.PHONY: infra zitadel up down logs reset backend-dev frontend-dev sqlc test test-backend test-frontend

infra:          ## Levanta solo PostgreSQL (para desarrollo con go run / pnpm dev)
	$(COMPOSE) up -d postgres

zitadel:        ## Levanta ZITADEL (identidad) en http://localhost:$(ZITADEL_PORT)
	$(COMPOSE) --profile auth up -d --wait zitadel-proxy

up:             ## Levanta todo el sistema en contenedores
	$(COMPOSE) --profile app up -d --build

down:           ## Detiene los contenedores (conserva los datos)
	$(COMPOSE) --profile app --profile auth down

logs:           ## Sigue los logs de todos los servicios
	$(COMPOSE) --profile app --profile auth logs -f

reset:          ## Detiene todo y BORRA las bases de datos locales, incluida la de ZITADEL (los documentos en R2 no se tocan)
	$(COMPOSE) --profile app --profile auth down -v

backend-dev:    ## Corre el backend en el host contra la infraestructura de `make infra`
	cd backend && DATABASE_URL='$(LOCAL_DATABASE_URL)' MIGRATION_DATABASE_URL='$(LOCAL_MIGRATION_DATABASE_URL)' \
		PORT=$(BACKEND_PORT) go run ./cmd/server

frontend-dev:   ## Corre Vite en el host (proxy de /api al backend)
	cd frontend && VITE_API_PROXY=http://localhost:$(BACKEND_PORT) pnpm dev

sqlc:           ## Regenera internal/repositories a partir de db/queries y db/migrations
	docker run --rm -u "$$(id -u):$$(id -g)" -v "$$PWD/backend":/src -w /src sqlc/sqlc generate

test: test-backend test-frontend

test-backend:   ## Tests de Go (los de integración levantan PostgreSQL con Testcontainers)
	cd backend && go test ./...

test-frontend:
	cd frontend && pnpm test
