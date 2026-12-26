# TenderSecure

Plataforma SaaS B2B para la **trazabilidad confiable del ciclo de vida de los documentos y de las acciones realizadas durante licitaciones**.

> Este repositorio contiene el **scaffolding inicial** del stack propuesto en [`DocumentacionInicial/Architecture.md`](DocumentacionInicial/Architecture.md). Todas las decisiones técnicas (ADRs) están **en discusión**; el código existe para evaluarlas en la práctica.

## Stack

| Capa | Tecnología |
| --- | --- |
| Frontend | React 19 + TypeScript + Vite + React Router (servido por nginx en contenedor) |
| Backend | Go + Gin |
| Base de datos | PostgreSQL 17 con Row-Level Security |
| Acceso a datos | pgx + sqlc |
| Migraciones | goose (embebidas en el binario) + migraciones de River |
| Jobs | River (cola sobre PostgreSQL) |
| Documentos | Cloudflare R2 (API S3) con *bucket lock* |
| Identidad | ZITADEL autoalojado (solo contenedores; aún sin conectar a la app) |
| Tests | `go test` + Testcontainers, Vitest |
| Despliegue | Docker Compose |

## Requisitos

| Herramienta | Versión mínima | Para qué |
| --- | --- | --- |
| Docker + Docker Compose v2 | Docker 24+ | Obligatorio: base de datos y sistema completo |
| Cuenta de Cloudflare con R2 | — | Obligatorio: bucket de documentos y token de API |
| GNU Make | cualquiera | Atajos (`make up`, `make test`, …). En Windows, usar WSL2 |
| Go | 1.27 | Solo para desarrollo local del backend y tests |
| Node.js | 24.15+ (rama 24 LTS) o 22.22.2+ (rama 22) | Solo para desarrollo local del frontend y tests |
| pnpm | 12 | Solo para desarrollo local del frontend y tests: `npm install -g pnpm` |

Comprobar:

```bash
docker --version && docker compose version && make --version
go version      # opcional
node --version  # opcional
pnpm --version  # opcional
```

## Inicio rápido (todo en contenedores)

```bash
# 1. Crear el archivo de configuración, cambiar las contraseñas y completar las variables R2_*
#    (el bucket se crea antes, en el panel de Cloudflare)
cp .env.example .env

# 2. Construir y levantar PostgreSQL, backend y frontend
make up

# 3. Verificar
curl http://localhost:8080/api/health
# {"checks":{"database":"ok","storage":"ok"},"status":"ok"}
```

Al iniciar, el backend **aplica automáticamente** las migraciones (goose + River) y **verifica el acceso al bucket** de R2; si falla, no arranca.

| Servicio | URL |
| --- | --- |
| Frontend | http://localhost:3000 |
| API (health) | http://localhost:8080/api/health |
| PostgreSQL | `localhost:5432` |

El sistema funciona correctamente cuando:

1. `curl http://localhost:8080/api/health` responde `200` con `"status":"ok"`.
2. http://localhost:3000 muestra **Estado: ok**, con `database: ok` y `storage: ok`.
3. `make logs` muestra `migraciones aplicadas` y `servidor escuchando` en el backend.

Para detener: `make down` (conserva los datos). Para borrar la base de datos local y empezar de cero: `make reset` (los documentos en R2 no se borran).

## Desarrollo local (recarga rápida)

PostgreSQL corre en Docker, los documentos van a R2 y el código corre en tu máquina:

```bash
make infra          # PostgreSQL
make backend-dev    # terminal 1: backend en http://localhost:8080
cd frontend && pnpm install && cd ..
make frontend-dev   # terminal 2: Vite en http://localhost:5173 (redirige /api al backend)
```

Si `make up` está corriendo, primero ejecuta `make down`: el backend en contenedor ocupa el puerto 8080.

## ZITADEL (identidad)

Todavía no está conectado al backend ni al frontend, por eso `make up` no lo levanta. Ver el [ADR-003](docs/Adr/003-integracion-zitadel.md).

Si tu `.env` es anterior a este cambio, copia desde `.env.example` las variables `ZITADEL_*`. Luego:

```bash
make zitadel
```

Registro público de una empresa: http://localhost:8085/ui/login/register/org (crea su organización y su primer usuario).

Consola: http://localhost:8085/ui/console. Usuario `admin@zitadel.localhost`, contraseña `ZITADEL_ADMIN_PASSWORD`. Las variables `ZITADEL_*` (salvo el puerto y el secreto de la cookie) y la configuración del registro solo se aplican en el primer arranque: para cambiarlas en local, usa `make reset` (borra también la base de datos de la app).

## Producción

En el VPS, con el DNS del dominio y del subdominio de ZITADEL apuntando a él y los puertos 80 y 443 abiertos:

```bash
cp infra/prod/.env.example infra/prod/.env   # completar todos los valores
docker compose -f infra/prod/docker-compose.yml up -d --build
curl https://<dominio>/api/health
curl https://<dominio de ZITADEL>/debug/ready
```

La consola de ZITADEL queda en `https://<dominio de ZITADEL>/ui/console`. Usuario inicial: `admin@zitadel.<dominio de ZITADEL>`; pide cambiar la contraseña al entrar.

Caddy obtiene y renueva los certificados HTTPS. PostgreSQL y el backend no quedan expuestos. Los comandos `make` son solo para desarrollo.

Antes de actualizar, respalda las dos bases de datos: el backend y ZITADEL aplican sus migraciones al arrancar. Guarda `ZITADEL_MASTERKEY` fuera del VPS: sin ella el respaldo de ZITADEL no sirve.

```bash
docker compose -f infra/prod/docker-compose.yml exec -T postgres sh -c 'pg_dump -U "$POSTGRES_USER" -Fc "$POSTGRES_DB"' > respaldo.dump
docker compose -f infra/prod/docker-compose.yml exec -T zitadel-postgres sh -c 'pg_dump -U "$POSTGRES_USER" -Fc "$POSTGRES_DB"' > respaldo-zitadel.dump
```

## Tests

```bash
make test           # backend + frontend
make test-backend   # requiere Docker: Testcontainers levanta un PostgreSQL efímero
make test-frontend
```

Los tests de integración (`backend/internal/tests/rls_test.go`) verifican, contra un PostgreSQL real:

- Una empresa solo ve sus propios datos (RLS).
- Sin tenant fijado no se ve ningún dato.
- Cada evento de la bitácora apunta al hash del anterior y el hash se puede recalcular.
- La bitácora es append-only: `UPDATE` y `DELETE` se rechazan.

Para omitirlos (sin Docker): `cd backend && go test -short ./...`.

## Comandos

| Comando | Qué hace |
| --- | --- |
| `make up` | Construye y levanta todo el sistema |
| `make down` | Detiene los contenedores (conserva datos) |
| `make reset` | Detiene y **borra** las bases de datos locales, incluida la de ZITADEL (no toca R2) |
| `make logs` | Sigue los logs |
| `make infra` | Solo PostgreSQL |
| `make zitadel` | Solo ZITADEL, en http://localhost:8085 |
| `make backend-dev` / `make frontend-dev` | Backend / frontend en el host |
| `make sqlc` | Regenera `backend/internal/repositories` desde `db/queries` y `db/migrations` |
| `make test` | Todos los tests |

## Estructura

```text
backend/
  cmd/server/          # main: config -> migraciones -> pool -> R2 -> River -> HTTP
  db/migrations/       # goose: esquema, políticas RLS, trigger append-only
  db/queries/          # SQL fuente para sqlc
  internal/
    audit/             # bitácora encadenada (SHA-256)
    config/            # variables de entorno
    database/          # pool, migraciones, WithTenantTx (SET LOCAL app.tenant_id)
    handlers/          # HTTP (Gin) -> servicios; formato de error §10
    jobs/              # workers de River
    middlewares/       # request_id (sesión y tenant: pendientes)
    repositories/      # código generado por sqlc (no editar a mano)
    storage/           # cliente S3 (Cloudflare R2)
    tests/             # integración con Testcontainers
frontend/src/          # app (rutas), features, layouts, lib, styles
infra/dev/             # docker-compose.yml de desarrollo (lo usa el Makefile)
infra/prod/            # docker-compose.yml de producción y su .env.example
infra/postgres/        # script de roles de PostgreSQL, compartido
DocumentacionInicial/  # PRD, arquitectura, modelo de datos, reglas
```

### Cómo agregar una query

1. Si cambia el esquema, crear `backend/db/migrations/0000N_descripcion.sql` con secciones `-- +goose Up` / `-- +goose Down`.
2. Escribir la query en `backend/db/queries/*.sql` con su anotación (`-- name: Nombre :one|:many|:exec`).
3. Ejecutar `make sqlc`.
4. Usarla dentro de `database.WithTenantTx(...)`, que fija el tenant para RLS.

## Problemas comunes y soluciones

### `Makefile: .env: No such file or directory`

No existe el archivo de configuración. Ejecuta `cp .env.example .env`.

### `Cannot connect to the Docker daemon` / `permission denied ... docker.sock`

- Docker no está corriendo: `sudo systemctl start docker`, o abre Docker Desktop.
- Tu usuario no está en el grupo `docker`: `sudo usermod -aG docker $USER` y luego cierra e inicia sesión.

### `Bind for 0.0.0.0:5432 failed: port is already allocated`

Otro proceso usa el puerto (típicamente un PostgreSQL instalado en el sistema). Cambia el puerto en `.env` (`POSTGRES_PORT=5433`, `BACKEND_PORT=8081`, etc.) y vuelve a ejecutar `make up`. Para ver quién lo usa: `ss -ltnp | grep 5432`.

### `password authentication failed for user "tendersecure_app"` o `role "tendersecure_app" does not exist`

El script `infra/postgres/01-roles.sh` **solo se ejecuta la primera vez** que se crea el volumen de PostgreSQL. Si cambiaste `APP_DB_PASSWORD` o `POSTGRES_PASSWORD` después, el volumen conserva los valores antiguos. Solución (borra los datos locales):

```bash
make reset && make up
```

### `01-roles.sh: /bin/sh^M: bad interpreter` o `permission denied` en el script de roles

Ocurre al clonar en Windows: el archivo quedó con saltos de línea CRLF o sin permiso de ejecución.

```bash
git config core.autocrlf input
sed -i 's/\r$//' infra/postgres/01-roles.sh
chmod +x infra/postgres/01-roles.sh
make reset && make up
```

### El backend se reinicia con `verificar bucket de R2`, o `/api/health` responde `503` con `storage` en error

- El bucket de `R2_BUCKET` no existe: créalo en el panel de Cloudflare (el backend no lo crea).
- `Access Denied` o firma inválida: revisa `R2_ACCESS_KEY_ID` / `R2_SECRET_ACCESS_KEY` y que el token tenga acceso a ese bucket.
- `R2_ENDPOINT` debe ser el endpoint S3 que muestra el bucket, con `https://` y sin el nombre del bucket al final.
- No hay salida a internet hacia Cloudflare.

### `/api/health` responde `503` con `database` en error

PostgreSQL no está disponible o la URL es incorrecta. Revisa `make logs` y que los valores de `.env` coincidan con los del volumen (ver el punto de `password authentication failed`).

### `permission denied for table ...` desde la aplicación

El rol de la app solo recibe permisos sobre las tablas creadas por `POSTGRES_USER` (vía `ALTER DEFAULT PRIVILEGES` en la primera migración). Si creaste tablas con otro usuario, o a mano, otórgalos en una migración nueva:

```sql
GRANT SELECT, INSERT, UPDATE, DELETE ON nueva_tabla TO tendersecure_app;
```

### Las consultas devuelven vacío aunque hay datos

Es RLS funcionando: la consulta se ejecutó sin tenant. Toda consulta de la app debe ir dentro de `database.WithTenantTx(ctx, pool, tenantID, ...)`.

Si, al revés, **ves datos de todas las empresas**, estás conectado como `tendersecure_owner` (el dueño ignora RLS). Revisa que `DATABASE_URL` use `tendersecure_app`.

### `audit_events es append-only: UPDATE no permitido`

Es intencional (ver ADR-007). Las correcciones se registran como un **evento nuevo**, nunca editando uno existente.

### Testcontainers: `Cannot connect to the Docker daemon` o el test se queda colgado

- Verifica `docker ps`.
- Con Docker rootless o Podman, exporta el socket: `export DOCKER_HOST=unix:///run/user/$(id -u)/docker.sock` (Podman: `.../podman/podman.sock`) y `export TESTCONTAINERS_RYUK_DISABLED=true`.
- Para correr sin Docker: `go test -short ./...`.

### `go: go.mod requires go >= 1.27`

Tu Go es más antiguo. Actualízalo, o deja que lo descargue solo: `export GOTOOLCHAIN=auto`.

### `Vite requires Node.js version 20.19+ or 22.12+`

Actualiza Node (recomendado: 24 LTS, por ejemplo con `nvm install 24` o `mise use node@24`).

### El frontend muestra `Error HTTP 502` / `504`, o Vite registra `ECONNREFUSED`

El backend no está corriendo o está en otro puerto. Inicia `make backend-dev` (o `make up`) y confirma que `BACKEND_PORT` en `.env` coincide.

### Cambié una query `.sql` y el código Go no la ve

`internal/repositories` es código generado: ejecuta `make sqlc`.

### Cambios en el código no aparecen con `make up`

`make up` reconstruye las imágenes (`--build`). Si aun así ves la versión vieja, fuerza la reconstrucción:

```bash
docker compose --env-file .env -f infra/dev/docker-compose.yml --profile app build --no-cache
```

## Pendiente (siguiente iteración)

- Autenticación con sesiones en BD y middleware de tenant (ADR-006).
- Modelo de datos completo en `DocumentacionInicial/DB_Diagram.md` (el esquema actual es de ejemplo).
- Versiones de documentos (ADR-010), recibos firmados (ADR-011) y borrado criptográfico.
- Decidir el proveedor de firma electrónica.
