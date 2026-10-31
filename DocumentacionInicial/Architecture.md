# Architecture — Arquitectura técnica del sistema

> Plantilla reutilizable para describir stack, estructura, capas, decisiones técnicas y scaffolding inicial. Debe responder cómo se construye el sistema, no qué funcionalidades tiene.

## 1. Resumen arquitectónico

```text
TenderSecure usa una arquitectura monolítica por capas con Vue como frontend, Go (Gin) como backend, PostgreSQL como base de datos (con Row-Level Security para aislar empresas), MinIO como almacenamiento de documentos versionados e inmutables, e integración externa de email (Fase 2). La propuesta de valor es la trazabilidad confiable del ciclo de vida de los documentos y de las acciones realizadas durante las licitaciones; por eso la prioridad técnica es, en orden: trazabilidad verificable, seguridad y modularidad.
```

## 2. Objetivos técnicos

- **Trazabilidad confiable (núcleo del producto)**: toda acción sobre una licitación o un documento genera un evento en la bitácora encadenada, y cada parte recibe un recibo firmado que puede verificar fuera del sistema.
- **Ciclo de vida documental inmutable**: cada versión de un documento se conserva para siempre con su hash; nunca se sobrescribe ni se borra.
- **Aislar los datos de cada empresa**: una empresa nunca puede leer documentos ni ofertas de otra, aunque exista un bug en la aplicación (RLS en PostgreSQL + prefijos por tenant en MinIO).
- **Bitácora verificable e inmutable** (RF02): cualquier alteración de un evento de auditoría debe ser detectable.
- **Reglas de negocio testeables**: el aislamiento entre empresas se demuestra con tests de integración contra un PostgreSQL real, no con mocks.
- **MVP acotado y seguro**: si falta tiempo, se recortan features, no seguridad ni tests.
- **Despliegue simple**: todo el sistema levanta con un solo `docker compose up` en un VPS.

## 3. Restricciones

| Restricción | Impacto |
| --- | --- |
| Lenguaje de backend Go obligatorio | No negociable. El framework HTTP, el acceso a datos, las migraciones y los jobs se eligen dentro del ecosistema Go. |
| Equipo de 3-5 devs, plazo de fin de semestre | Monolito sin microservicios ni Kubernetes. Se puede dividir el trabajo entre frontend y backend. Se evitan herramientas con curva de aprendizaje alta. |
| Infraestructura: Docker Compose en un VPS | Un solo host. PostgreSQL y MinIO corren como contenedores, sin servicios gestionados. Se evita agregar infraestructura extra (por ejemplo, Redis). |
| Compliance: datos sensibles y privacidad (Ley de Protección de Datos Personales, ISO 27001), firma electrónica (Ley 19.799) | Aislamiento por tenant en la base de datos, documentos fuera de la BD con cifrado y acceso temporal, sesiones revocables y bitácora auditada de accesos. |

## 4. Stack tecnológico

| Capa | Tecnología | Motivo |
| --- | --- | --- |
| Frontend | Vue 3 + Vite (+ Pinia, Vue Router) | Curva de aprendizaje baja para el equipo; SPA servida por el mismo dominio que la API (cookies de sesión sin CORS complejo). `[pendiente: ¿TypeScript?]` |
| Backend | Go | Exigido por el curso; binario único, fácil de contenerizar, concurrencia nativa para workers. |
| HTTP framework | Gin | El más documentado del ecosistema Go, rápido de aprender. Regla: solo los handlers conocen `*gin.Context`; hacia abajo viaja `context.Context`. |
| Base de datos | PostgreSQL | Relacional, transaccional y con Row-Level Security nativo para el aislamiento multi-tenant. |
| Acceso a datos | pgx + sqlc | SQL explícito y auditable, código Go tipado generado. Control total de la transacción, necesario para fijar `SET LOCAL app.tenant_id` en cada request. |
| Migraciones | goose | Migraciones en SQL versionadas, incluidas las políticas RLS y los triggers de la bitácora. sqlc lee el esquema directamente desde ellas. |
| Almacenamiento de archivos | MinIO (API S3) con versionado y Object Lock (WORM) | Saca los PDF pesados y sensibles de la base de datos. Cada versión es un objeto nuevo que no se puede modificar ni borrar. Ofrece cifrado del lado del servidor y URLs prefirmadas de corta duración, y corre en Docker Compose. |
| Auth | Sesiones en BD + cookie `HttpOnly`/`Secure`/`SameSite` | Revocación inmediata (por ejemplo, si se roba una sesión o un empleado deja la empresa); es lo más simple para un monolito con un solo frontend. |
| Jobs | River (cola sobre PostgreSQL) | No agrega infraestructura. Los jobs se encolan en la misma transacción que el dato que los origina. Incluye reintentos y estado persistente. |
| Testing | `go test` + Testcontainers (backend), Vitest (frontend) | Los tests de integración corren contra un PostgreSQL real con RLS activo, para probar que la Empresa A no ve los datos de la Empresa B. |
| Deploy | Docker Compose en VPS | Un solo host, bajo costo y fácil de reproducir en local. |

## 5. Estilo arquitectónico

### Patrón principal

`Layered Architecture` (monolito por capas)

### Flujo recomendado

```text
Request
  -> Middleware (sesión -> user_id, tenant_id, rol; request_id)
  -> Router / Handler (Gin)
  -> Service / Use Case          (abre la transacción)
  -> Repository (sqlc + pgx)     (SET LOCAL app.tenant_id dentro de la tx)
  -> PostgreSQL (RLS) / MinIO / River
```

### Responsabilidades por capa

#### Router / Handler / Controller

- Parsear request.
- Validar formato básico.
- Extraer contexto de autenticación (lo deja en `context.Context` el middleware de sesión).
- Llamar al caso de uso pasando `c.Request.Context()`, **nunca** `*gin.Context`, para que los services sean reutilizables desde workers y tests.
- Traducir errores a HTTP.
- No contener reglas de negocio.

#### Service / Use Case

- Implementar reglas de negocio.
- Validar permisos específicos del recurso (RBAC por rol).
- Orquestar transacciones: abrir la tx, fijar el tenant y hacer commit o rollback.
- Aplicar idempotencia.
- Registrar el evento de auditoría y encolar jobs **dentro de la misma transacción**. Toda acción de negocio emite su evento: un caso de uso sin evento se considera incompleto.
- Tras el commit, devolver al usuario el recibo firmado del evento.

#### Repository / Gateway

- Encapsular queries (sqlc) y persistencia.
- Ejecutarse siempre sobre la transacción recibida, que ya tiene `app.tenant_id` fijado.
- No decidir reglas de negocio.
- Exponer métodos alineados al dominio.
- Gateway de almacenamiento (`internal/storage`): subir objetos y emitir URLs prefirmadas en MinIO.

#### Jobs / Workers

- Ejecutar tareas diferidas (River): alertas de vencimiento, limpieza de objetos huérfanos y verificación de la cadena de auditoría.
- Reintentar operaciones externas.
- Registrar estado e intentos.
- Fijar el tenant correspondiente antes de tocar datos de una empresa.
- No bloquear respuestas HTTP.

## 6. Scaffolding inicial

```text
/
  DocumentacionInicial/
    PRD.md
    Design.md
    DB_Diagram.md
    Architecture.md
    Implementation_phases.md
    Rules.md
  backend/
    cmd/
      server/
        main.go
    db/
      migrations/        # goose (esquema, políticas RLS, triggers de auditoría)
      queries/           # SQL fuente para sqlc
    sqlc.yaml
    internal/
      config/
      database/          # pool, migraciones (goose + River), WithTenantTx
      domain/
      handlers/
      services/
      repositories/      # código generado por sqlc + wrappers de tx/tenant
      middlewares/       # sesión, tenant, request_id
      storage/           # cliente MinIO
      audit/             # bitácora encadenada, recibos firmados y verificación
      jobs/              # workers River
      tests/             # integración con Testcontainers
  frontend/
    src/
      app/
      router/
      stores/            # Pinia
      features/
      components/
      layouts/
      composables/
      lib/
      styles/
  infra/
    docker/
      docker-compose.yml # backend, frontend, postgres, minio
      postgres/01-roles.sh # crea el rol tendersecure_app (sin BYPASSRLS)
  .env.example
  Makefile
  README.md
```

## 7. Configuración y ambientes

| Ambiente | Uso | Base de datos | Integraciones |
| --- | --- | --- | --- |
| Local | Desarrollo individual | PostgreSQL en Docker Compose | MinIO local; email a consola o Mailpit |
| Test | CI / `go test` | PostgreSQL efímero (Testcontainers) | MinIO efímero o mock |
| Staging | Validación funcional (opcional) | PostgreSQL en el VPS | MinIO; SMTP sandbox |
| Producción | Usuarios reales | PostgreSQL en el VPS con respaldos | MinIO con SSE; SMTP real `[pendiente: proveedor]` |

### Variables de entorno

| Variable | Requerida | Descripción | Ejemplo |
| --- | --- | --- | --- |
| `APP_ENV` | Sí | Ambiente de ejecución | `local` |
| `DATABASE_URL` | Sí | Conexión a BD (rol de la app, **sin** ser dueño de las tablas) | `postgres://tendersecure_app:***@postgres:5432/tendersecure` |
| `MIGRATION_DATABASE_URL` | Sí | Conexión con el rol dueño del esquema; solo para aplicar migraciones al iniciar | `postgres://tendersecure_owner:***@postgres:5432/tendersecure` |
| `SESSION_SECRET` | Sí | Firma de la cookie de sesión | `***` |
| `SESSION_TTL` | Sí | Duración de la sesión | `8h` |
| `MINIO_ENDPOINT` | Sí | Endpoint de MinIO | `minio:9000` |
| `MINIO_ACCESS_KEY` | Sí | Credencial de MinIO | `***` |
| `MINIO_SECRET_KEY` | Sí | Credencial de MinIO | `***` |
| `MINIO_BUCKET` | Sí | Bucket de documentos | `vault` |
| `RECEIPT_SIGNING_KEY` | Sí | Clave privada Ed25519 para firmar recibos (la clave pública se publica) | `***` |
| `SMTP_HOST` / `SMTP_USER` / `SMTP_PASS` | No (Fase 2) | Envío de alertas por email | `smtp.example.com` |

## 8. Seguridad

- Autenticación: sesiones almacenadas en BD, con cookie `HttpOnly`, `Secure` y `SameSite=Lax`, y revocación inmediata al borrar la sesión.
- Autorización: RBAC por rol (ADMIN / USER) en los services, más **Row-Level Security por `tenant_id`** en PostgreSQL como defensa en profundidad.
- RLS: el rol de BD de la aplicación no es dueño de las tablas (así RLS siempre aplica). Cada transacción ejecuta `SET LOCAL app.tenant_id`, y las políticas filtran con `current_setting('app.tenant_id')`.
- Documentos: se guardan en MinIO bajo el prefijo `/<tenant_id>/...`, con cifrado SSE, y solo se acceden mediante URLs prefirmadas de corta duración, emitidas después de validar el permiso y registrar el acceso en la bitácora.
- Secretos: nunca commitear; usar variables de entorno o un secret manager.
- Contraseñas/tokens: guardar hash, no texto plano.
- Inputs: validar en backend aunque el frontend valide.
- Transporte: TLS obligatorio en producción.
- Auditoría: registrar acciones sensibles (vistas y descargas de ofertas, cambios de estado y firmas) en la bitácora encadenada.
- Recibos: cada evento entrega a la parte involucrada un recibo `{event_id, timestamp, hash_evento, hash_documento}` firmado con Ed25519. La clave pública se publica para que cualquiera pueda verificarlo sin depender de TenderSecure.
- Firma electrónica (Ley 19.799): `[pendiente: firma simple o avanzada, y proveedor]`.

## 9. Transacciones e idempotencia

Toda operación que modifique más de una tabla o recurso externo debe definir:

- Límite transaccional.
- Qué ocurre si falla a mitad.
- Si se puede reintentar.
- Clave de idempotencia si aplica.
- Eventos/auditoría emitidos.

Reglas concretas de TenderSecure:

- Toda operación de BD corre dentro de una transacción que fija `SET LOCAL app.tenant_id`.
- El evento de auditoría y los jobs de River se insertan **en la misma transacción** que el cambio de negocio: si hay rollback, no queda ni evento ni job huérfano.
- Subida de documentos: primero se sube a MinIO y luego se hace commit de la fila en la BD. Si el commit falla, el objeto queda huérfano y un job de limpieza lo elimina.
- Versiones de documentos: subir una nueva versión crea un objeto nuevo en MinIO (Object Lock) y una fila nueva `document_versions` con su SHA-256; el documento solo cambia su puntero a la versión vigente. Las versiones anteriores nunca se modifican.
- Estado + eventos: el estado se guarda en columnas (por ejemplo, `offers.status`) y cada cambio de estado registra su evento en la misma transacción. Los eventos no son la fuente de verdad del estado (no es event sourcing), pero ningún estado cambia sin evento.
- Recibos: se firman y entregan después del commit; si la firma falla, el recibo se puede regenerar desde el evento ya persistido.
- Bitácora (RF02): tabla append-only. Cada evento guarda `hash = SHA-256(payload_canónico ‖ hash_anterior)`, y el payload incluye el hash SHA-256 del documento visto o descargado. Un trigger rechaza `UPDATE` y `DELETE`. Un job periódico recalcula la cadena para detectar alteraciones.

## 10. Manejo de errores

Formato recomendado:

```json
{
  "error": {
    "code": "RESOURCE_NOT_FOUND",
    "message": "Mensaje legible para el cliente",
    "details": {},
    "request_id": "..."
  }
}
```

Los servicios devuelven errores de dominio y la capa HTTP los traduce a status codes. Un recurso de otro tenant se responde como `404` (no `403`), para no revelar que existe.

## 11. Observabilidad

- Logs estructurados con `request_id`, `user_id` y `tenant_id` (nunca contenido de documentos ni datos sensibles).
- Métricas mínimas: latencia, errores, throughput.
- Healthcheck de API, base de datos y MinIO.
- Estado de la cola River (jobs fallidos y en reintento).
- Trazas si el sistema lo justifica.

## 12. Decisiones arquitectónicas

> **Estado:** todas las decisiones son propuestas y están pendientes de discusión con el equipo. El scaffolding del repositorio implementa esta propuesta para poder evaluarla en la práctica; si una decisión cambia, se ajusta el código.

| ID | Decisión | Contexto | Consecuencia | Estado |
| --- | --- | --- | --- | --- |
| ADR-001 | Backend en Go | Exigido por el curso | Stack de backend limitado al ecosistema Go | Propuesta (en discusión) |
| ADR-002 | Monolito por capas | 3-5 devs, un semestre, un VPS | Simple de desplegar y depurar; escalar implica escalar todo el binario | Propuesta (en discusión) |
| ADR-003 | Aislamiento multi-tenant con Row-Level Security | Datos sensibles entre empresas competidoras; un bug no debe filtrar datos | Defensa en BD; obliga a fijar el tenant en cada tx y a probarlo con tests de integración | Propuesta (en discusión) |
| ADR-004 | Documentos en MinIO, no en la BD | PDF pesados y sensibles; respaldos de la BD livianos | Dos almacenes que mantener consistentes (job de limpieza de huérfanos) | Propuesta (en discusión) |
| ADR-005 | pgx + sqlc en lugar de un ORM | Control explícito de transacciones para RLS y SQL auditable | Más SQL escrito a mano; menos "magia" | Propuesta (en discusión) |
| ADR-006 | Sesiones en BD con cookie en lugar de JWT | Necesidad de revocar el acceso inmediatamente | Una lectura de BD por request; requiere protección CSRF (`SameSite`) | Propuesta (en discusión) |
| ADR-007 | Bitácora append-only con hash encadenado SHA-256 | RF02 y auditorías: detectar cualquier alteración | Escrituras de auditoría serializadas por cadena; job de verificación | Propuesta (en discusión) |
| ADR-008 | Jobs con River sobre PostgreSQL | Alertas y limpiezas sin agregar Redis al VPS | Carga extra sobre PostgreSQL; suficiente para la escala del MVP | Propuesta (en discusión) |
| ADR-009 | PostgreSQL como única base de datos; campos dinámicos de formularios en `JSONB` | Se evaluó NoSQL para formularios con campos variables, pero RLS, las transacciones atómicas con la auditoría y River dependen de PostgreSQL | Flexibilidad sin un segundo motor. La validación de `data` contra el `schema` de la plantilla ocurre en el service. Los campos que se filtran u ordenan (por ejemplo, las fechas de cierre) van en columnas normales | Propuesta (en discusión) |
| ADR-010 | Versiones de documentos inmutables (MinIO Object Lock + `document_versions`) | La propuesta de valor es la trazabilidad del ciclo de vida documental; hay que poder probar qué decía cada versión | Más almacenamiento; nunca se borra una versión (excepto por política de retención legal futura) | Propuesta (en discusión) |
| ADR-011 | Recibos firmados (Ed25519) por evento, entregados a cada parte | El hash encadenado no impide que el operador reescriba la cadena completa; las partes necesitan pruebas que no dependan de confiar en TenderSecure | Gestión y rotación de la clave de firma; el operador no puede negar un recibo emitido | Propuesta (en discusión) |
| ADR-012 | Estado en columnas + evento obligatorio en la misma transacción (no event sourcing) | Consultas simples para un equipo de 3-5 devs en un semestre, sin perder trazabilidad | El estado y los eventos podrían divergir si se salta el service; se mitiga con tests y permisos de BD | Propuesta (en discusión) |

## 13. Checklist de arquitectura

- [x] El stack está definido y justificado.
- [x] Las capas tienen responsabilidades claras.
- [x] Existe scaffolding inicial.
- [x] La estrategia de configuración por ambiente está clara.
- [x] Seguridad, errores y transacciones tienen reglas explícitas.
- [x] Hay una sección para decisiones técnicas.
- [ ] La arquitectura no contradice el PRD ni el modelo de datos. *(Pendiente: `DB_Diagram.md` aún no define `tenant_id` ni la tabla de bitácora.)*
