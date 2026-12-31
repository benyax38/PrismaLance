# ADR 003: Módulo base de Licitaciones, estandarización de Identidad y endpoints v1

## Estado

Aceptado

## Contexto

TenderSecure requiere implementar el ciclo de vida base de las licitaciones (borrador, requisitos documentales, invitaciones a proveedores, publicación y cambios de estado) manteniendo un PR acotado, una arquitectura modular limpia en Go + PostgreSQL y coherencia estricta en la nomenclatura de archivos entre todos los módulos del backend.

## Decisiones tomadas

### 1. Modelo de datos del módulo `licitaciones` (`00002_licitaciones_base.sql`)

Se implementaron tres tablas relacionales mediante migraciones incrementales con Goose:

- **`licitaciones`**: entidad principal (código único, `empresa_mandante_id`, `creado_por_id`, título, descripción, moneda, monto estimado, visibilidad del monto, estado del ciclo de vida y fechas clave).
- **`licitacion_requisitos`**: requisitos documentales asociados a una licitación (categoría, `nivel_dia_cero`, obligatoriedad, vigencia y orden).
- **`licitacion_invitaciones`**: relación entre la licitación y las empresas proveedoras invitadas por RUT, con su propio estado (`INVITADO`, `ACEPTADA`, `RECHAZADA`, `ADJUDICADA`).

### 2. Estandarización de arquitectura y renombrado de archivos

Se unificó la estructura por capas (`domain`, `dto`, `handler`, `repository`, `service`) con nombres explícitos por módulo para evitar colisiones y facilitar la navegación:

- **Módulo `identidad` (renombrado y estandarizado):**
  - `domain/`: `userEntity.go`, `roles.go`, `errors.go`
  - `dto/`: `authDTO.go`, `userDTO.go`
  - `handler/`: `identidadHandler.go`
  - `repository/`: `identidadRepository.go`
  - `service/`: `identidadService.go`, `identidadService_test.go`
- **Módulo `licitaciones` (nuevo):**
  - `domain/`: `licitacion.go`
  - `dto/`: `licitacionDTO.go`
  - `handler/`: `licitacionHandler.go`
  - `repository/`: `licitacionRepository.go`
  - `service/`: `licitacionService.go`
- **Limpieza de estructura:** se eliminó la carpeta temporal `internal/platform/auth` para evitar lógica de autenticación prematura o duplicada fuera del módulo correspondiente.

### 3. Reglas de negocio implementadas en `licitacionService.go`

- Toda licitación nace en estado `BORRADOR` con código autogenerado.
- Solo se permite editar la licitación (`PUT`) o agregar requisitos mientras esté en `BORRADOR`.
- Se bloquea la auto-invitación de la empresa mandante.
- No se permite publicar una licitación sin al menos un requisito documental y un proveedor invitado.
- Las transiciones de estado (`PUBLICADA` → `EN_EVALUACION` → `ADJUDICADA`, etc.) y las respuestas de invitación (`ACEPTADA` / `RECHAZADA`) actualizan marcas de tiempo y validan consistencia.

### 4. Endpoints implementados hasta el momento

#### Módulo `identidad`

| Método | Endpoint                | Handler     | Descripción                                               |
| :----- | :---------------------- | :---------- | :-------------------------------------------------------- |
| `GET`  | `/health`               | `Health`    | Verifica estado del servidor y conexión a PostgreSQL.     |
| `POST` | `/api/v1/auth/register` | `Register`  | Registra usuario, empresa y membresía inicial.            |
| `POST` | `/api/v1/auth/login`    | `Login`     | Autentica credenciales y crea sesión.                     |
| `GET`  | `/api/v1/usuarios`      | `ListUsers` | Lista los usuarios registrados (nuevo getter de soporte). |

#### Módulo `licitaciones`

| Método  | Endpoint                                | Handler             | Descripción                                                    |
| :------ | :-------------------------------------- | :------------------ | :------------------------------------------------------------- |
| `POST`  | `/api/v1/licitaciones`                  | `Create`            | Crea una licitación en estado `BORRADOR`.                      |
| `GET`   | `/api/v1/licitaciones`                  | `List`              | Lista las licitaciones existentes.                             |
| `GET`   | `/api/v1/licitaciones/:id`              | `GetDetalle`        | Obtiene la licitación junto con sus requisitos e invitaciones. |
| `PUT`   | `/api/v1/licitaciones/:id`              | `UpdateDraft`       | Edita datos de una licitación en `BORRADOR`.                   |
| `POST`  | `/api/v1/licitaciones/:id/requisitos`   | `AddRequisito`      | Agrega un requisito documental (solo en `BORRADOR`).           |
| `POST`  | `/api/v1/licitaciones/:id/invitaciones` | `InviteProveedor`   | Invita a un proveedor registrado mediante su RUT.              |
| `POST`  | `/api/v1/licitaciones/:id/publicar`     | `Publish`           | Publica la licitación tras validar requisitos mínimos.         |
| `PATCH` | `/api/v1/licitaciones/:id/estado`       | `ChangeEstado`      | Avanza el estado del ciclo de vida de la licitación.           |
| `PATCH` | `/api/v1/licitaciones/:id/invitacion`   | `RespondInvitacion` | Permite al proveedor aceptar o rechazar la invitación.         |

### 5. Base de datos y entorno local

- Se corrigieron las migraciones Goose y la inicialización del rol `tendersecure_app` mediante `infra/postgres/01-roles.sh` y los volúmenes de desarrollo en `infra/dev/docker-compose.yml`.
- El flujo completo E2E (registro, borrador, requisitos, invitación, publicación, detalle, aceptación del proveedor y cambio a `EN_EVALUACION`) fue validado manualmente mediante Postman contra el entorno local.

### 6. Alcance postergado deliberadamente

- **Middleware de Auth y RBAC:** los endpoints de licitaciones se mantienen sin middleware de autenticación en este PR, recibiendo explícitamente los IDs de usuario/empresa en el payload para pruebas locales. Se implementará en un issue dedicado.
- **Tests de integración con Testcontainers:** se descartan temporalmente en este PR para mantener el foco en el CRUD y reglas de negocio, conservando el test unitario existente (`identidadService_test.go`).

## Consecuencias

- **Positivas:** el diseño permite incorporar `licitacion_etapas`, `documentos` (por etapa/requisito), `ofertas` y `auditoria` mediante migraciones y módulos aditivos sin modificar las tablas ni los contratos actuales.
- **Riesgos controlados:** los endpoints de `/api/v1/licitaciones` y `/api/v1/usuarios` no están protegidos por sesión ni roles en esta etapa; no deben exponerse en producción hasta completar el issue de Auth/RBAC.
