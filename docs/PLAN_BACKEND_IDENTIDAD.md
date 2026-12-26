# Plan: backend mínimo de identidad y roles

> Estado: primera implementación realizada; quedan decisiones de evolución para discusión.

## 1. Objetivo de esta iteración

Crear un backend Go mínimo, vacío en comportamiento de negocio, que contenga únicamente la base de identidad necesaria para el futuro sistema de licitaciones privadas:

- organizaciones mandantes;
- usuarios internos y usuarios proveedores;
- roles fijos y pertenencia organizacional;
- sesiones revocables;
- provisión del primer administrador de una organización;
- base preparada para aislamiento por empresa (`tenant_id`) y RBAC.

Quedan fuera de esta iteración las licitaciones, invitaciones, postulaciones, documentos, revisiones, auditoría de negocio, notificaciones y adjudicaciones.

## 2. Decisiones de alcance

### 2.1 Roles iniciales

Los roles funcionales definidos en `roles_y_permisos.md` serán valores fijos, no cargos configurables:

- `PLATFORM_ADMIN`: opera la plataforma global, sin acceso a datos confidenciales de clientes.
- `ADMIN`: administra usuarios, configuración y operación completa de su organización.
- `GESTOR`: gestionará licitaciones cuando ese módulo exista.
- `REVISOR`: evaluará documentos asignados cuando ese módulo exista.
- `AUDITOR`: tendrá acceso de solo lectura cuando ese módulo exista.
- `PROVEEDOR`: representa a una empresa oferente y podrá participar en licitaciones de múltiples mandantes.

El cargo (`cargo`) será texto informativo y nunca se usará para autorizar acciones.

### 2.2 Separación de tipos de cuenta

Se propone no mezclar en una única membresía los dos contextos de usuario:

- usuarios de plataforma (`PLATFORM_ADMIN`), sin organización mandante;
- usuarios internos, pertenecientes a una sola organización mandante;
- usuarios proveedores, asociados a una empresa proveedora y potencialmente relacionados con múltiples organizaciones mandantes mediante futuras invitaciones.

## 3. Estructura de carpetas propuesta

```text
backend/
├── cmd/
│   └── server/
│       └── main.go
├── db/
│   ├── migrations/
│   │   └── 00001_identidad_base.sql
│   └── embed.go
├── internal/
│   ├── platform/
│   │   ├── config/
│   │   │   └── config.go
│   │   ├── database/
│   │   │   ├── postgres.go
│   │   │   └── migrate.go
│   │   ├── auth/
│   │   │   └── middleware.go
│   │   └── httpx/
│   │       └── response.go
│   └── modules/
│       └── identidad/
│           ├── domain.go
│           ├── repository.go
│           ├── service.go
│           ├── handler.go
│           └── service_test.go
├── .dockerignore
├── Dockerfile
├── go.mod
└── go.sum
```

En esta fase no se crearán módulos vacíos para licitaciones, documentos o proveedores si todavía no contienen casos de uso. La estructura sí deja un punto claro para agregarlos después.

## 4. Modelo mínimo de datos propuesto

### 4.1 `organizations`

Representa a una empresa mandante cliente de la plataforma.

| Campo | Tipo sugerido | Reglas |
|---|---|---|
| `id` | `uuid` | PK, generado por la BD |
| `rut` | `varchar(20)` | Obligatorio, único; formato normalizado por la aplicación |
| `legal_name` | `text` | Obligatorio |
| `trade_name` | `text` | Opcional |
| `status` | enum/texto controlado | `ACTIVE`, `SUSPENDED` |
| `plan` | enum/texto controlado | Plan inicial; catálogo mínimo pendiente de definir |
| `created_at` | `timestamptz` | Obligatorio |
| `updated_at` | `timestamptz` | Obligatorio |
| `suspended_at` | `timestamptz` | Nulo si está activa |
| `suspension_reason` | `text` | Obligatorio si se suspende |

### 4.2 `users`

Identidad autenticable de una persona.

| Campo | Tipo sugerido | Reglas |
|---|---|---|
| `id` | `uuid` | PK |
| `email` | `citext`/texto normalizado | Obligatorio, único global para login |
| `password_hash` | `text` | Obligatorio; nunca se guarda la contraseña |
| `first_name` | `text` | Obligatorio |
| `last_name` | `text` | Obligatorio |
| `phone` | `text` | Opcional |
| `status` | enum/texto controlado | `ACTIVE`, `INACTIVE` |
| `last_login_at` | `timestamptz` | Opcional |
| `created_at` | `timestamptz` | Obligatorio |
| `updated_at` | `timestamptz` | Obligatorio |

### 4.3 `company_memberships`

Pertenencia de un usuario interno a una organización mandante. Es la fuente de su contexto `tenant_id` y rol organizacional.

| Campo | Tipo sugerido | Reglas |
|---|---|---|
| `id` | `uuid` | PK |
| `organization_id` | `uuid` | FK a `organizations`, obligatorio |
| `user_id` | `uuid` | FK a `users`, obligatorio |
| `role` | enum/texto controlado | Solo `ADMIN`, `GESTOR`, `REVISOR`, `AUDITOR` |
| `job_title` | `text` | Cargo informativo, opcional |
| `status` | enum/texto controlado | `ACTIVE`, `INACTIVE` |
| `created_at` | `timestamptz` | Obligatorio |
| `updated_at` | `timestamptz` | Obligatorio |
| `deactivated_at` | `timestamptz` | Nulo si está activa |

Restricción: un usuario no puede tener dos membresías activas en la misma organización. La primera versión asumirá que cada usuario interno pertenece a una sola organización, tal como establece el documento funcional; se debe confirmar si el modelo futuro permitirá membresías en varias organizaciones.

### 4.4 `platform_roles` o representación de `PLATFORM_ADMIN`

Propuesta inicial: no crear una tabla genérica de roles todavía. `PLATFORM_ADMIN` se representará mediante una tabla separada `platform_memberships`:

| Campo | Tipo sugerido | Reglas |
|---|---|---|
| `id` | `uuid` | PK |
| `user_id` | `uuid` | FK a `users`, único |
| `role` | enum/texto controlado | Solo `PLATFORM_ADMIN` |
| `status` | enum/texto controlado | `ACTIVE`, `INACTIVE` |
| `created_at` | `timestamptz` | Obligatorio |
| `updated_at` | `timestamptz` | Obligatorio |

Esto refuerza que un operador de plataforma no recibe accidentalmente acceso tenant por tener una membresía de cliente. Alternativamente, podemos usar una tabla `user_roles` polimórfica, pero no se recomienda para este MVP porque debilita la claridad de las fronteras de acceso.

### 4.5 `supplier_companies`

Empresa proveedora identificada por RUT. No es una organización mandante.

| Campo | Tipo sugerido | Reglas |
|---|---|---|
| `id` | `uuid` | PK |
| `rut` | `varchar(20)` | Obligatorio, único |
| `legal_name` | `text` | Obligatorio |
| `trade_name` | `text` | Opcional |
| `status` | enum/texto controlado | `ACTIVE`, `INACTIVE` |
| `created_at` | `timestamptz` | Obligatorio |
| `updated_at` | `timestamptz` | Obligatorio |

### 4.6 `supplier_memberships`

Asocia usuarios proveedores a una empresa proveedora.

| Campo | Tipo sugerido | Reglas |
|---|---|---|
| `id` | `uuid` | PK |
| `supplier_company_id` | `uuid` | FK, obligatorio |
| `user_id` | `uuid` | FK, obligatorio |
| `job_title` | `text` | Informativo, opcional |
| `status` | enum/texto controlado | `ACTIVE`, `INACTIVE` |
| `created_at` | `timestamptz` | Obligatorio |
| `updated_at` | `timestamptz` | Obligatorio |

El rol funcional de esta relación será `PROVEEDOR`. No debe confundirse con una invitación: la invitación será una entidad futura asociada a una licitación y una organización mandante.

### 4.7 `sessions`

Sesiones revocables almacenadas en PostgreSQL.

| Campo | Tipo sugerido | Reglas |
|---|---|---|
| `id` | `uuid` | PK |
| `user_id` | `uuid` | FK a `users`, obligatorio |
| `token_hash` | `bytea`/texto | Único; nunca guardar el token plano |
| `expires_at` | `timestamptz` | Obligatorio |
| `revoked_at` | `timestamptz` | Nulo si sigue válida |
| `ip_address` | `inet` | Opcional |
| `user_agent` | `text` | Opcional |
| `created_at` | `timestamptz` | Obligatorio |
| `last_seen_at` | `timestamptz` | Opcional |

Una sesión válida requiere usuario activo, membresía/contexto activo, no estar revocada y no estar expirada.

## 5. Reglas que deben quedar implementadas en la primera migración

1. RUT de organización mandante y proveedor único después de normalización.
2. Email de login único y normalizado.
3. Un solo rol organizacional por trabajador.
4. `PLATFORM_ADMIN` no pertenece a una organización mandante por defecto.
5. No se puede desactivar ni cambiar el rol del último `ADMIN` activo de una organización.
6. No se puede crear una sesión para un usuario inactivo.
7. Las tablas tenant de la aplicación deben quedar preparadas para RLS mediante `organization_id`/`tenant_id`.
8. Las fechas de creación/actualización deben ser consistentes y las sesiones deben poder revocarse.

Las reglas complejas de autorización deben vivir en `service.go`, no en handlers. Los constraints de base de datos se usarán para invariantes simples y defensa en profundidad.

## 6. Casos de uso mínimos del servicio

### Plataforma

- crear organización mandante;
- suspender/reactivar organización con motivo;
- provisionar el primer `ADMIN`;
- crear o desactivar un `PLATFORM_ADMIN` mediante operación interna segura.

### Administración de organización

- iniciar sesión;
- cerrar/revocar sesión;
- invitar o crear trabajador interno;
- asignar `ADMIN`, `GESTOR`, `REVISOR` o `AUDITOR`;
- editar cargo informativo;
- desactivar trabajador respetando el último `ADMIN`.

### Proveedor

- crear/activar empresa proveedora por RUT;
- asociar un usuario a la empresa proveedora;
- iniciar y cerrar sesión.

No se implementarán aún endpoints de licitaciones ni permisos sobre recursos de negocio.

## 7. Endpoints tentativos

La lista exacta queda pendiente, pero el mínimo podría ser:

```text
POST   /api/v1/auth/login
POST   /api/v1/auth/logout
GET    /api/v1/auth/me

POST   /api/v1/platform/organizations
PATCH  /api/v1/platform/organizations/:id/status
POST   /api/v1/platform/organizations/:id/first-admin

GET    /api/v1/members
POST   /api/v1/members
PATCH  /api/v1/members/:id
PATCH  /api/v1/members/:id/status
```

Los endpoints de plataforma requerirán `PLATFORM_ADMIN`; los endpoints de miembros requerirán `ADMIN` y estarán limitados al `organization_id` del contexto de sesión.

## 8. Orden de implementación posterior a la aprobación

1. Confirmar decisiones abiertas de este documento.
2. Crear el scaffolding Go y dependencias mínimas (`gin`, `pgx/v5`, `goose`, hashing de contraseñas y configuración).
3. Crear la migración `00001_identidad_base.sql` con tipos, tablas, índices, constraints y RLS base.
4. Implementar `embed.go`, pool PostgreSQL y runner de Goose.
5. Implementar dominio, repositorio, servicio y middleware de sesión/RBAC.
6. Implementar handlers mínimos de autenticación, organización y miembros.
7. Agregar tests unitarios de autenticación/RBAC y tests de invariantes de administración.
8. Conectar `main.go`, healthcheck y configuración local sin agregar todavía lógica de licitaciones.

## 9. Decisiones abiertas para discutir

1. **¿El email será único global?** Esta propuesta dice que sí para simplificar login; debemos confirmar si una misma persona podrá usar correos distintos por contexto.
2. **¿Un usuario podrá pertenecer a más de una organización mandante?** El documento de roles dice que no; eso afecta el diseño futuro de membresías.
3. **¿Los proveedores podrán tener varios contactos/usuarios desde el MVP?** La propuesta los modela desde ya para no acoplar la invitación a un único correo.
4. **¿`plan` y límites pertenecen a esta primera migración?** El rol `PLATFORM_ADMIN` los administra, pero podríamos dejarlos como campos mínimos hasta definir el catálogo comercial.
5. **¿Usaremos `organization_id` o el nombre `tenant_id`?** Se recomienda `organization_id` en el dominio y exponerlo como tenant en middleware/RLS, o adoptar `tenant_id` de forma consistente desde el inicio.
6. **¿Se requiere verificación de email, recuperación de contraseña y MFA ahora?** Son importantes para producción, pero no están detallados en los cuatro documentos y deberían acordarse antes de incluirlos.
7. **¿Se necesita auditoría de identidad desde esta fase?** Los documentos exigen trazabilidad; se propone dejar una tabla de auditoría para la siguiente decisión, salvo que el equipo quiera incluirla ya en la migración base.

## 10. Criterio de aceptación de la fase

La fase se considerará terminada cuando exista un backend que pueda:

- levantar con PostgreSQL;
- migrar las entidades de identidad;
- crear una organización y su primer `ADMIN` desde una operación de plataforma;
- autenticar usuarios mediante sesión revocable;
- administrar miembros y roles respetando el último `ADMIN`;
- diferenciar correctamente `PLATFORM_ADMIN`, miembros mandantes y proveedores;
- demostrar con tests que un usuario de una organización no accede al contexto de otra.

## 11. Cambios implementados en esta primera versión

- Se creó el scaffolding Go bajo `backend/cmd`, `backend/db` e `internal`.
- Se agregó la migración Goose `00001_identidad_base.sql` con organizaciones, usuarios, membresías internas, membresías de plataforma y sesiones.
- Se agregó conexión PostgreSQL con `pgxpool` y migraciones embebidas con `go:embed`.
- Se implementó registro mínimo de una organización con su primer `ADMIN`.
- Se implementó login con bcrypt y token de sesión almacenado como hash SHA-256.
- Se expusieron `GET /health`, `POST /api/v1/auth/register` y `POST /api/v1/auth/login`.
- Se agregó un test unitario inicial para normalización de email.
- `go test ./...` fue ejecutado correctamente.
- Docker Compose no pudo arrancarse en el entorno de desarrollo porque Docker Desktop no tenía disponible `dockerDesktopLinuxEngine`; queda pendiente repetir esa prueba con Docker iniciado.

