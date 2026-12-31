# Architecture — Arquitectura técnica del sistema

> Plantilla reutilizable para describir stack, estructura, capas, decisiones técnicas y scaffolding inicial. Debe responder cómo se construye el sistema, no qué funcionalidades tiene.

## 1. Resumen arquitectónico

```text
TenderSecure usa una arquitectura monolítica por capas con React como frontend, Go (Gin) como backend, PostgreSQL como base de datos (con Row-Level Security para aislar empresas), Cloudflare R2 (API S3) como almacenamiento de documentos versionados e inmutables, e integración externa de email (Fase 2). La propuesta de valor es la trazabilidad confiable del ciclo de vida de los documentos y de las acciones realizadas durante las licitaciones; por eso la prioridad técnica es, en orden: trazabilidad verificable, seguridad y modularidad.
```

## 2. Objetivos técnicos

- **Trazabilidad confiable (núcleo del producto)**: toda acción sobre una licitación o un documento genera un evento en la bitácora encadenada, y cada parte recibe un recibo firmado que puede verificar fuera del sistema.
- **Ciclo de vida documental inmutable**: cada versión de un documento se conserva para siempre con su hash; nunca se sobrescribe ni se borra.
- **Aislar los datos de cada empresa**: una empresa nunca puede leer documentos ni ofertas de otra, aunque exista un bug en la aplicación (RLS en PostgreSQL + prefijos por tenant en R2).
- **Bitácora verificable e inmutable** (RF02): cualquier alteración de un evento de auditoría debe ser detectable.
- **Reglas de negocio testeables**: la lógica vive en los services y se prueba con tests unitarios, sin base de datos ni R2.
- **MVP acotado y seguro**: si falta tiempo, se recortan features, no seguridad ni tests.
- **Despliegue simple**: la aplicación y PostgreSQL levantan con un solo `docker compose up` en un VPS; los documentos viven en Cloudflare R2.

## 3. Restricciones

| Restricción | Impacto |
| --- | --- |
| Lenguaje de backend Go obligatorio | No negociable. El framework HTTP, el acceso a datos, las migraciones y los jobs se eligen dentro del ecosistema Go. |
| Equipo de 3-5 devs, plazo de fin de semestre | Monolito sin microservicios ni Kubernetes. Se puede dividir el trabajo entre frontend y backend. Se evitan herramientas con curva de aprendizaje alta. |
| Infraestructura: Docker Compose en un VPS + Cloudflare R2 | Un solo host. PostgreSQL corre como contenedor, sin base de datos gestionada. La única excepción gestionada es R2 para los documentos (sin costo de salida de datos y sin disco que administrar en el VPS). Se evita agregar infraestructura extra (por ejemplo, Redis). |
| Compliance: datos sensibles y privacidad (Ley de Protección de Datos Personales, ISO 27001), firma electrónica (Ley 19.799) | Aislamiento por tenant en la base de datos, documentos fuera de la BD con cifrado y acceso temporal, sesiones revocables y bitácora auditada de accesos. |

## 4. Stack tecnológico

| Capa | Tecnología | Motivo |
| --- | --- | --- |
| Frontend | React 19 + TypeScript + Vite + React Router | SPA servida por el mismo dominio que la API (cookies de sesión sin CORS complejo). TypeScript en modo estricto detecta en el build los errores de contrato con la API. |
| Backend | Go | Exigido por el curso; binario único, fácil de contenerizar, concurrencia nativa para workers. |
| HTTP framework | Gin | El más documentado del ecosistema Go, rápido de aprender. Regla: solo los handlers conocen `*gin.Context`; hacia abajo viaja `context.Context`. |
| Base de datos | PostgreSQL | Relacional, transaccional y con Row-Level Security nativo para el aislamiento multi-tenant. |
| Acceso a datos | pgx + sqlc | SQL explícito y auditable, código Go tipado generado. Control total de la transacción, necesario para fijar `SET LOCAL app.tenant_id` en cada request. |
| Migraciones | goose | Migraciones en SQL versionadas, incluidas las políticas RLS y los triggers de la bitácora. sqlc lee el esquema directamente desde ellas. |
| Almacenamiento de archivos | Cloudflare R2 (API S3) con *bucket locks* (retención WORM por prefijo) | Saca los PDF pesados y sensibles de la base de datos. Cada versión es un objeto nuevo con su propia clave, que el *bucket lock* impide modificar o borrar (R2 no usa el versionado de S3; no hace falta, porque nunca se sobrescribe una clave). Cifra en reposo, emite URLs prefirmadas de corta duración y no cobra salida de datos. Se usa desde Go con el SDK de S3 apuntando al endpoint de R2. |
| Auth | Sesiones en BD + cookie `HttpOnly`/`Secure`/`SameSite` | Revocación inmediata (por ejemplo, si se roba una sesión o un empleado deja la empresa); es lo más simple para un monolito con un solo frontend. |
| Jobs | River (cola sobre PostgreSQL) | No agrega infraestructura. Los jobs se encolan en la misma transacción que el dato que los origina. Incluye reintentos y estado persistente. |
| Testing | `go test` (backend), Vitest (frontend) | Tests unitarios de la lógica de negocio en la capa de servicio, con dobles de prueba para repositorios y R2 (ver `Rules.md` §8). Excepción existente: `rls_test.go` usa Testcontainers para probar que la Empresa A no ve los datos de la Empresa B. |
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
  -> PostgreSQL (RLS) / R2 / River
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
- Validar permisos específicos del recurso: rol (RBAC) y asignación del usuario a la licitación o al requisito.
- Orquestar transacciones: abrir la tx, fijar el tenant y hacer commit o rollback.
- Aplicar idempotencia.
- Registrar el evento de auditoría y encolar jobs **dentro de la misma transacción**. Toda acción de negocio emite su evento: un caso de uso sin evento se considera incompleto.
- Tras el commit, devolver al usuario el recibo firmado del evento.

#### Repository / Gateway

- Encapsular queries (sqlc) y persistencia.
- Ejecutarse siempre sobre la transacción recibida, que ya tiene `app.tenant_id` fijado.
- No decidir reglas de negocio.
- Exponer métodos alineados al dominio.
- Gateway de almacenamiento (`internal/storage`): subir objetos, copiarlos del prefijo temporal al definitivo y emitir URLs prefirmadas en R2.

#### Jobs / Workers

- Ejecutar tareas diferidas (River): alertas de vencimiento, limpieza de objetos huérfanos y verificación de la cadena de auditoría.
- Ejecutar los cambios de estado por reloj que define el [PRD.md](PRD.md) (RN-2 a RN-5): cierre de recepción y de evaluación, expiración de invitaciones y paso de documentos a `VENCIDO`.
- Enviar los recordatorios al proveedor (72 h, 24 h y 6 h antes de `cierre_recepcion`) y la alerta de avance bajo al `GESTOR` (48 h antes).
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
      storage/           # cliente S3 apuntando a Cloudflare R2
      audit/             # bitácora encadenada, recibos firmados y verificación
      jobs/              # workers River
      tests/             # integración con Testcontainers
  frontend/
    src/
      app/               # Rutas con React Router
      features/
      components/
      layouts/
      hooks/             # Hooks compartidos
      lib/
      styles/
  infra/
    dev/docker-compose.yml  # backend, frontend, postgres con puertos en el host (los documentos van a R2)
    prod/docker-compose.yml # lo mismo detrás de Caddy (HTTPS); solo publica 80 y 443
    prod/.env.example
    postgres/01-roles.sh    # compartido: crea el rol tendersecure_app (sin BYPASSRLS)
  .env.example
  Makefile
  README.md
```

## 7. Configuración y ambientes

| Ambiente | Uso | Base de datos | Integraciones |
| --- | --- | --- | --- |
| Local | Desarrollo individual | PostgreSQL en Docker Compose | Bucket R2 de desarrollo (credenciales por desarrollador); email a consola o Mailpit |
| Test | CI / `go test` | Dobles de prueba en los services; PostgreSQL efímero solo para `rls_test.go` | Doble de prueba del gateway de R2; sin bucket ni credenciales |
| Staging | Validación funcional (opcional) | PostgreSQL en el VPS | Bucket R2 de staging; SMTP sandbox |
| Producción | Usuarios reales | PostgreSQL en el VPS con respaldos | Bucket R2 de producción con *bucket lock*; SMTP real `[pendiente: proveedor]` |

### Variables de entorno

| Variable | Requerida | Descripción | Ejemplo |
| --- | --- | --- | --- |
| `APP_ENV` | Sí | Ambiente de ejecución | `local` |
| `DATABASE_URL` | Sí | Conexión a BD (rol de la app, **sin** ser dueño de las tablas) | `postgres://tendersecure_app:***@postgres:5432/tendersecure` |
| `MIGRATION_DATABASE_URL` | Sí | Conexión con el rol dueño del esquema; solo para aplicar migraciones al iniciar | `postgres://tendersecure_owner:***@postgres:5432/tendersecure` |
| `SESSION_SECRET` | Sí | Firma de la cookie de sesión | `***` |
| `SESSION_TTL` | Sí | Duración de la sesión | `8h` |
| `R2_ENDPOINT` | Sí | Endpoint S3 de R2 de la cuenta | `https://<account_id>.r2.cloudflarestorage.com` |
| `R2_ACCESS_KEY_ID` | Sí | Credencial de API de R2 (acotada al bucket) | `***` |
| `R2_SECRET_ACCESS_KEY` | Sí | Credencial de API de R2 | `***` |
| `R2_BUCKET` | Sí | Bucket de documentos del ambiente | `tendersecure-vault-dev` |
| `RECEIPT_SIGNING_KEY` | Sí | Clave privada Ed25519 para firmar recibos (la clave pública se publica) | `***` |
| `SMTP_HOST` / `SMTP_USER` / `SMTP_PASS` | No (Fase 2) | Envío de alertas por email | `smtp.example.com` |

## 8. Seguridad

- Autenticación: sesiones almacenadas en BD, con cookie `HttpOnly`, `Secure` y `SameSite=Lax`, y revocación inmediata al borrar la sesión.
- Autorización: RBAC por rol (`PLATFORM_ADMIN`, `ADMIN`, `GESTOR`, `REVISOR`, `AUDITOR` y `PROVEEDOR`; matriz en la sección 5 del [PRD.md](PRD.md)) y por asignación en los services, más **Row-Level Security por `tenant_id`** en PostgreSQL como defensa en profundidad.
- RLS: el rol de BD de la aplicación no es dueño de las tablas (así RLS siempre aplica). Cada transacción ejecuta `SET LOCAL app.tenant_id`, y las políticas filtran con `current_setting('app.tenant_id')`.
- Neutralidad de la plataforma: las rutas de licitaciones, postulaciones y bóveda documental siempre deniegan el acceso a `PLATFORM_ADMIN`.
- Proveedores: un `PROVEEDOR` solo accede a sus propias invitaciones y postulaciones, y nunca ve a otros oferentes.
- `[pendiente]` Tenant de cuentas sin organización: `PLATFORM_ADMIN` no pertenece a ninguna y un `PROVEEDOR` participa con varias. Falta definir qué `app.tenant_id` fija cada request en esos casos.
- Documentos: se guardan en R2 bajo el prefijo `vault/<tenant_id>/...`, cifrados en reposo y protegidos por un *bucket lock* sobre `vault/`. Los buckets se crean con la jurisdicción `us` de R2, para que la ubicación de los datos quede fija (R2 no tiene región en Sudamérica; la transferencia internacional de datos personales queda pendiente de revisión legal por la Ley 21.719). Solo se acceden mediante URLs prefirmadas de corta duración, emitidas después de validar el permiso y registrar el acceso en la bitácora.
- Secretos: nunca commitear; usar variables de entorno o un secret manager.
- Contraseñas/tokens: guardar hash, no texto plano.
- Inputs: validar en backend aunque el frontend valide.
- Transporte: TLS obligatorio en producción.
- Auditoría: registrar acciones sensibles (vistas y descargas de ofertas, cambios de estado y firmas) en la bitácora encadenada.
- Recibos: cada evento entrega a la parte involucrada un recibo `{event_id, timestamp, hash_evento, hash_documento}` firmado con Ed25519. La clave pública se publica para que cualquiera pueda verificarlo sin depender de TenderSecure.
- Firma electrónica (Ley 19.799): solo Firma Electrónica Simple nativa, para la aceptación de bases y la declaración de responsabilidad. Se registra de forma inmutable la identidad del usuario, RUT de la empresa, correo, fecha/hora, origen de sesión y las huellas de los documentos incluidos. La firma avanzada (FEA) nativa queda fuera de alcance; un documento que la exige se sube ya firmado.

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
- Subida de documentos: el archivo se sube primero al prefijo temporal `staging/<tenant_id>/...`, que no tiene *bucket lock* y tiene una regla de ciclo de vida que borra los objetos después de 1 día. Después se hace commit de la fila en la BD y, tras el commit, un job copia el objeto a `vault/<tenant_id>/...` (bloqueado) y actualiza su ubicación. Si el commit falla, el objeto de `staging/` se borra solo; nunca queda un huérfano en `vault/`, donde el bloqueo impediría borrarlo.
- Filtros de carga: antes de aceptar un archivo en la bóveda, el backend valida peso (5 KB a 20 MB), formato real, integridad, que no tenga contraseña, al menos 1 página si es PDF, que su huella no se repita en otro requisito de la postulación y la vigencia declarada (PRD, RN-5). Si falla, no se crea la versión.
- Versiones de documentos: subir una nueva versión crea un objeto nuevo en R2 bajo `vault/` (protegido por el *bucket lock*) y una fila nueva `document_versions` con su SHA-256; el documento solo cambia su puntero a la versión vigente. Las versiones anteriores nunca se modifican.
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
- Healthcheck de API, base de datos y acceso al bucket de R2.
- Estado de la cola River (jobs fallidos y en reintento).
- Trazas si el sistema lo justifica.

## 12. Decisiones arquitectónicas

> **Estado:** todas las decisiones son propuestas y están pendientes de discusión con el equipo. El scaffolding del repositorio implementa esta propuesta para poder evaluarla en la práctica; si una decisión cambia, se ajusta el código.

| ID | Decisión | Contexto | Consecuencia | Estado |
| --- | --- | --- | --- | --- |
| ADR-001 | Backend en Go | Exigido por el curso | Stack de backend limitado al ecosistema Go | Propuesta (en discusión) |
| ADR-002 | Monolito por capas | 3-5 devs, un semestre, un VPS | Simple de desplegar y depurar; escalar implica escalar todo el binario | Propuesta (en discusión) |
| ADR-003 | Aislamiento multi-tenant con Row-Level Security | Datos sensibles entre empresas competidoras; un bug no debe filtrar datos | Defensa en BD; obliga a fijar el tenant en cada tx y a probarlo con tests de integración | Propuesta (en discusión) |
| ADR-004 | Documentos en Cloudflare R2, no en la BD | PDF pesados y sensibles; respaldos de la BD livianos; R2 no cobra salida de datos ni exige administrar disco en el VPS | Dos almacenes que mantener consistentes (prefijo `staging/` con expiración + copia a `vault/` tras el commit). Dependencia de un servicio externo y de conexión a internet también en local y test | Propuesta (en discusión) |
| ADR-005 | pgx + sqlc en lugar de un ORM | Control explícito de transacciones para RLS y SQL auditable | Más SQL escrito a mano; menos "magia" | Propuesta (en discusión) |
| ADR-006 | Sesiones en BD con cookie en lugar de JWT | Necesidad de revocar el acceso inmediatamente | Una lectura de BD por request; requiere protección CSRF (`SameSite`) | Propuesta (en discusión) |
| ADR-007 | Bitácora append-only con hash encadenado SHA-256 | RF02 y auditorías: detectar cualquier alteración | Escrituras de auditoría serializadas por cadena; job de verificación | Propuesta (en discusión) |
| ADR-008 | Jobs con River sobre PostgreSQL | Alertas y limpiezas sin agregar Redis al VPS | Carga extra sobre PostgreSQL; suficiente para la escala del MVP | Propuesta (en discusión) |
| ADR-009 | PostgreSQL como única base de datos; campos dinámicos de formularios en `JSONB` | Se evaluó NoSQL para formularios con campos variables, pero RLS, las transacciones atómicas con la auditoría y River dependen de PostgreSQL | Flexibilidad sin un segundo motor. La validación de `data` contra el `schema` de la plantilla ocurre en el service. Los campos que se filtran u ordenan (por ejemplo, las fechas de cierre) van en columnas normales | Propuesta (en discusión) |
| ADR-010 | Versiones de documentos inmutables (R2 *bucket lock* sobre `vault/` + `document_versions`) | La propuesta de valor es la trazabilidad del ciclo de vida documental; hay que poder probar qué decía cada versión | Más almacenamiento; nunca se borra una versión (excepto por política de retención legal futura) | Propuesta (en discusión) |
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
