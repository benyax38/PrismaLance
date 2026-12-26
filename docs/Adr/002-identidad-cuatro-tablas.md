# ADR-002: Identidad MVP en cuatro tablas

## Estado

Aprobada para la Etapa 0 simplificada e implementada.

## Contexto

TenderSecure necesita una base mínima para registrar personas, asociarlas a una empresa, asignar un rol fijo y autenticar sesiones. El alcance actual se limita a identidad y acceso; no implementa todavía licitaciones, documentos, invitaciones, auditoría ni RLS.

## Decisión

La identidad inicial usa exactamente cuatro tablas PostgreSQL, con nombres en español y `snake_case`:

- `empresas`: RUT, razón social, correo de contacto, tipo mandante y estado activo.
- `usuarios`: identidad única de login, hash de contraseña, nombre completo, estado y marca `es_admin_plataforma`.
- `miembros_empresa`: vínculo único entre usuario y empresa, rol fijo (`ADMIN`, `GESTOR`, `REVISOR`, `AUDITOR`, `PROVEEDOR`) y cargo informativo.
- `sesiones`: token almacenado como hash, rol y empresa contextual, expiración y revocación.

No se separan mandantes/proveedores ni auditores externos en tablas adicionales. Existe un login único para personas. `PLATFORM_ADMIN` se representa en `usuarios` y una sesión de ese rol debe tener `empresa_id = NULL`. En el MVP cada usuario tiene una única membresía mediante `UNIQUE (usuario_id)`.

## Estructura implementada

```text
backend/
├── cmd/server/main.go
├── db/
│   ├── migrations/00001_identidad_base.sql
│   └── embed.go
├── internal/
│   ├── platform/
│   │   ├── config/config.go
│   │   └── database/
│   │       ├── postgres.go
│   │       └── migrate.go
│   └── modules/identidad/
│       ├── domain/
│       │   ├── entities.go
│       │   ├── roles.go
│       │   └── errors.go
│       ├── dto/
│       │   ├── auth.go
│       │   └── responses.go
│       ├── handler/handler.go
│       ├── repository/repository.go
│       └── service/
│           ├── service.go
│           └── service_test.go
├── Dockerfile
├── go.mod
└── go.sum
```

### Responsabilidad de los archivos

- `cmd/server/main.go`: carga configuración, ejecuta Goose, abre el pool PostgreSQL, construye el servicio/handler, registra rutas Gin y levanta HTTP.
- `db/embed.go`: incrusta las migraciones SQL dentro del binario mediante `go:embed`.
- `db/migrations/00001_identidad_base.sql`: crea las cuatro tablas, restricciones, índices, permisos para `tendersecure_app` y operaciones Goose `Up/Down`.
- `platform/config/config.go`: valida `DATABASE_URL`, configura puerto y duración de sesión.
- `platform/database/postgres.go`: crea el `pgxpool`, limita conexiones y verifica conectividad con `Ping`.
- `platform/database/migrate.go`: ejecuta migraciones Goose usando la conexión de migración y el filesystem embebido.
- `domain/entities.go`: modelo interno de usuario autenticado.
- `domain/roles.go`: constantes de roles funcionales.
- `domain/errors.go`: errores de dominio de identidad.
- `dto/auth.go`: contratos de entrada para registro/login.
- `dto/responses.go`: contrato de salida de usuario sin exponer `password_hash`.
- `handler/handler.go`: controladores HTTP para `/health`, `/api/v1/auth/register` y `/api/v1/auth/login`; valida JSON y traduce errores a respuestas HTTP.
- `service/service.go`: genera hash bcrypt, registra usuario/empresa/membresía en una transacción, valida credenciales y crea sesiones con token SHA-256.
- `repository/repository.go`: punto de extensión para extraer las consultas del servicio; actualmente contiene el adaptador mínimo del pool y será ampliado al crecer el módulo.
- `service/service_test.go`: test unitario inicial del paquete de identidad.

## Infraestructura implementada

```text
infra/
├── dev/
│   ├── .env
│   ├── .env.example
│   ├── docker-compose.yml
│   └── README.md
├── postgres/01-roles.sh
└── prod/docker-compose.yml
```

- `infra/dev/docker-compose.yml`: levanta PostgreSQL, backend y frontend sin perfiles; exige las variables del `.env`, construye el backend y espera el healthcheck de PostgreSQL.
- `infra/dev/.env`: configuración local, no debe versionarse.
- `infra/dev/.env.example`: plantilla de variables de desarrollo.
- `infra/dev/README.md`: comandos oficiales de arranque desde `infra/dev` o desde la raíz con `--env-file`.
- `infra/postgres/01-roles.sh`: crea el rol técnico `tendersecure_app` con `LOGIN`, `NOSUPERUSER` y `NOBYPASSRLS`, y le concede conexión a la base. No crea roles funcionales; esos viven en las tablas de identidad.
- `infra/prod/docker-compose.yml`: configuración reservada para producción y separada del flujo local.

## Endpoints implementados

- `GET /health`
- `POST /api/v1/auth/register`
- `POST /api/v1/auth/login`

El registro crea una persona, una empresa mandante y su membresía `ADMIN`. El login devuelve el usuario y un token de sesión. Las guardas RBAC, logout, endpoint `me` y CRUD de miembros quedan para la siguiente iteración.

## Consecuencias

- La separación por módulo mantiene juntas las piezas de identidad, pero separa entidades, DTOs, handlers, servicios y repositorio.
- El esquema queda preparado para crecer mediante migraciones incrementales.
- No existe todavía RLS ni auditoría, por decisión explícita de alcance.
- El rol técnico de PostgreSQL y los roles funcionales de negocio son conceptos distintos.
- Desarrollo local se inicia con `docker compose up --build` desde `infra/dev`.

## Validación

- `go test ./...` compila y pasa.
- La imagen Docker del backend compila correctamente.
- La migración `00001_identidad_base.sql` se aplica al iniciar el backend.
- El flujo de registro/login fue probado contra los contenedores mediante HTTP.
