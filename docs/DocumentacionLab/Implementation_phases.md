# Backend Implementation Phases — Plan de implementación por fases

> Plan incremental para construir el backend de **TenderSecure** bajo un monolito modular en Go (`net/http`, `pgx/v5`, `goose`) y PostgreSQL 17. La primera entrega se acota al mínimo funcional: conexión e integración base, login/sesiones y manejo de roles (`PLATFORM_ADMIN`, `ADMIN`, `GESTOR`, `REVISOR`, `AUDITOR`, `PROVEEDOR`), escalando desde ahí en fases posteriores.

## 1. Criterio de trabajo

Cada fase debe cerrar un flujo vertical verificable (sin piezas desconectadas ni sobre-ingeniería temprana):

```text
Migración SQL (goose) -> Repository (pgxpool) -> Service (reglas/RBAC) -> Handler (HTTP) -> Tests -> Documentación / ADR
```

## 2. Definición de terminado por fase

- [ ] Migraciones aplicadas en entorno limpio (`Up` y `Down` verificados).
- [ ] Reglas de negocio y permisos en la capa `service` (sin SQL en handlers).
- [ ] Validación de entradas y códigos de error consistentes.
- [ ] Tests unitarios o de integración proporcionales al riesgo.
- [ ] Documentación afectada actualizada (`DB_Diagram.md`, `Architecture.md` y registro en `docs/Adr/`).
- [ ] Flujo comprobado manualmente de extremo a extremo.

## 3. Fase 0 — Base técnica e integración mínima

**Objetivo:** dejar el backend limpio, conectado a PostgreSQL y con integración inicial verificada.

**Incluye:**

- Estructura modular en `backend/` (`cmd/server`, `db/migrations`, `internal/platform`, `internal/modules/identidad`).
- Configuración por ambiente (`APP_ENV`, `PORT`, `DATABASE_URL`, `MIGRATION_DATABASE_URL`).
- Pool `pgx/v5` y runner embebido de `goose`.
- Migración base `00001_identidad_base.sql` (`empresas`, `usuarios`, `miembros_empresa`, `sesiones`).
- Logger estructurado básico, manejo común de errores JSON y CORS/headers mínimos para integración con el frontend.
- Endpoint `GET /health` con ping a PostgreSQL.

**Entregable:** API arranca en Docker Compose, conecta a PostgreSQL y responde `/health` integrada con el frontend.

## 4. Fase 1 — Identidad, login y manejo de roles (MVP de acceso)

**Objetivo:** habilitar registro/alta básica, login/logout funcional y guardas de roles que organicen los permisos de la aplicación.

**Incluye:**

- CRUD básico de `usuarios` (con `bcrypt` y sin exponer `password_hash`).
- Alta/asociación mínima de `empresas` y `miembros_empresa` con rol fijo (`ADMIN`, `GESTOR`, `REVISOR`, `AUDITOR`, `PROVEEDOR`) y `cargo` informativo.
- Login y logout sobre `sesiones` (token opaco hasheado o cookie `HttpOnly` revocable), fijando `rol` y `empresa_id` (`NULL` solo para `PLATFORM_ADMIN`).
- Middleware de autenticación y guardas RBAC en `internal/platform/auth` (respetando neutralidad de `PLATFORM_ADMIN` y regla MVP de 1 usuario = 1 membresía).
- Tests de acceso permitido/denegado por rol y cierre de sesión.

**Entregable:** flujo de login/logout operativo y rutas protegidas por rol listas para ser consumidas por los siguientes módulos.

**Checklist específico:**

- [ ] Contraseñas con hash seguro (`bcrypt`).
- [ ] Sesiones revocables con contexto validado por constraint.
- [ ] Bloqueo de escalamiento de privilegios y acceso cruzado entre roles.
- [ ] Tests de login válido/inválido y autorización por rol.

## 5. Fase 2 — Núcleo de dominio (Licitaciones e Invitaciones)

**Objetivo:** incorporar el primer módulo de negocio sobre la base de identidad y roles.

**Incluye:**

- Módulo `internal/modules/licitaciones` (migración incremental).
- CRUD y estados básicos de licitaciones asociadas a una empresa mandante (`es_mandante = true`).
- Invitación de proveedores por RUT (bloqueando auto-invitación).
- Validación de permisos por rol (`ADMIN` / `GESTOR` operan; `AUDITOR` solo lectura; `PROVEEDOR` solo procesos invitados).

**Entregable:** mandantes y proveedores pueden operar el ciclo básico de licitaciones e invitaciones.

## 6. Fase 3 — Gestión documental y consistencia transaccional

**Objetivo:** sumar trazabilidad documental inmutable y operaciones ACID.

**Incluye:**

- Módulo `internal/modules/documentos` (requisitos Día Cero, postulaciones, versiones inmutables).
- Integración con almacenamiento de objetos (p. ej. Cloudflare R2) y control de concurrencia/idempotencia.
- Transacciones atómicas para cambios de estado críticos.

**Entregable:** carga, revisión y versionado de documentos sin sobrescritura destructiva.

## 7. Fase 4 — Auditoría, RLS y automatizaciones

**Objetivo:** endurecer el aislamiento y la verificabilidad del sistema.

**Incluye:**

- Row-Level Security (RLS) en PostgreSQL sobre el contexto de sesión.
- Bitácora append-only / encadenada (`audit_events`).
- Módulo `internal/modules/recordatorios` y jobs asíncronos/notificaciones (sin bloquear la API).

**Entregable:** aislamiento garantizado a nivel de BD y trazabilidad auditable.

## 8. Fase 5 — Endurecimiento y despliegue

**Objetivo:** preparar el backend para operación continua.

**Incluye:**

- Tests de integración críticos y revisión de seguridad.
- Observabilidad (métricas/logs sin datos sensibles) y limpieza de deuda técnica.
- Documentación de despliegue actualizada en `docs/`.

**Entregable:** release estable para staging/producción.

## 9. Plantilla por módulo

### Módulo `[Nombre]`

| Campo            | Definición                                                          |
| ---------------- | ------------------------------------------------------------------- |
| Objetivo         | `[Qué resuelve]`                                                    |
| Actores          | `[PLATFORM_ADMIN / ADMIN / GESTOR / REVISOR / AUDITOR / PROVEEDOR]` |
| Tablas afectadas | `[Tablas]`                                                          |
| Endpoints        | `[Rutas]`                                                           |
| Riesgo           | `Bajo / Medio / Alto`                                               |

#### Implementación

1. Migración incremental (`goose`)
2. `repository.go`
3. `service.go`
4. `handler.go`
5. Tests
6. Documentación / ADR

#### Casos de prueba mínimos

- Éxito
- Validación de entrada
- Autorización (rol permitido / denegado)
- Conflicto o concurrencia (si aplica)

## 10. Orden recomendado de implementación

1. Revisar alcance en `Roles_y_Permisos.md` y `DB_Diagram.md`.
2. Confirmar estructura/capas en `Architecture.md`.
3. Definir contrato HTTP.
4. Crear migración SQL.
5. Implementar `repository` -> `service` -> `handler`.
6. Agregar tests y actualizar documentación/ADR.

## 11. Registro de avance

| Fase   | Estado        | Fecha        | Notas                                                             |
| ------ | ------------- | ------------ | ----------------------------------------------------------------- |
| Fase 0 | `En progreso` | `2026-12-26` | Reconstrucción base en rama `5-actualización-backend` (Issue #5). |
| Fase 1 | `Pendiente`   | —            | Login, sesiones y guardas RBAC sobre `identidad`.                 |
| Fase 2 | `Pendiente`   | —            | Módulo `licitaciones` e invitaciones.                             |

## 12. Checklist anti-caos

- [ ] No se implementa frontend contra endpoints no documentados.
- [ ] No hay SQL en handlers.
- [ ] No se mezclan reglas de negocio con formato HTTP.
- [ ] Toda migración nueva actualiza `DB_Diagram.md`.
- [ ] Ninguna fase se cierra sin prueba manual y registro de cambios.
