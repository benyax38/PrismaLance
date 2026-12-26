````markdown
# DB_Diagram.md

> Modelo lógico y físico de base de datos de **TenderSecure** (alcance inicial: identidad, empresas, roles y sesiones — Issue #5 / Etapa 0 simplificada). Los módulos de licitaciones, invitaciones, postulaciones, bóveda documental inmutable, RLS y bitácora encadenada se incorporan de forma incremental en migraciones posteriores.

## 1. Propósito del modelo

Definir el esquema relacional mínimo en español para soportar el registro, la autenticación y la segregación de roles en TenderSecure, alineado con `Roles_y_Permisos.md`, `Architecture.md` y la reconstrucción modular del backend.

| Campo                  | Definición                                                                               |
| ---------------------- | ---------------------------------------------------------------------------------------- |
| Motor de base de datos | `PostgreSQL 17`                                                                          |
| Acceso a datos         | `pgx/v5` (`pgxpool`) con control explícito de transacciones                              |
| Migraciones            | SQL versionadas embebidas con `goose` (`backend/db/migrations/00001_identidad_base.sql`) |
| Estado del documento   | `Vigente (Base Etapa 0 — Incremental)`                                                   |

## 2. Convenciones

- Nombres de tablas, columnas y restricciones en `snake_case` y en español.
- Claves primarias: `uuid` generadas con `gen_random_uuid()`.
- Claves foráneas físicas obligatorias en relaciones de dominio.
- Timestamps en UTC con `timestamptz` (`creado_en`, `expira_en`, `revocada_en`).
- Baja lógica mediante `activa` / `activo` (sin borrar historial de cuentas ni membresías).
- Separación estricta entre **rol fijo** (define permisos) y **cargo** (texto informativo).

## 3. Glosario de entidades (alcance base)

| Entidad            | Descripción                                                                                            | Rol / Alcance            |
| ------------------ | ------------------------------------------------------------------------------------------------------ | ------------------------ |
| `empresas`         | Registro único por `rut` de empresas que actúan como mandantes (`es_mandante = true`) y/o proveedoras. | Base organizacional      |
| `usuarios`         | Identidad única de inicio de sesión (`correo`, `password_hash`, `es_admin_plataforma`).                | Identidad global         |
| `miembros_empresa` | Vínculo entre un `usuario` y una `empresa`, fijando su único `rol` operativo y su `cargo` informativo. | Membresía y roles        |
| `sesiones`         | Sesiones activas o revocadas que fijan el contexto (`rol` + `empresa_id` cuando aplica).               | Autenticación y contexto |

## 4. Estado del esquema

| Módulo / entidad                                                                | Estado                  | Notas                                                       |
| ------------------------------------------------------------------------------- | ----------------------- | ----------------------------------------------------------- |
| Identidad y roles base (`empresas`, `usuarios`, `miembros_empresa`, `sesiones`) | Base definida           | Migración inicial `00001_identidad_base.sql` (Issue #5).    |
| Licitaciones, requisitos e invitaciones                                         | Incremental (pendiente) | Siguiente migración tras estabilizar identidad y sesiones.  |
| Postulaciones, documentos, versiones y FES                                      | Incremental (pendiente) | Inmutabilidad y compuerta "Día Cero" en dos niveles.        |
| RLS (`app.actor_type`, `empresa_id`/tenant) y `audit_events`                    | Incremental (pendiente) | Se activan en migración posterior sobre la base ya estable. |

## 5. Diagrama DBML

```dbml
Project TenderSecure_Base {
  database_type: 'PostgreSQL'
  Note: 'Esquema base de identidad, empresas, roles y sesiones (alcance incremental)'
}

Table empresas {
  id uuid [primary key]
  rut varchar [not null, unique]
  razon_social varchar [not null]
  correo_contacto varchar [not null]
  es_mandante boolean [not null, default: false]
  activa boolean [not null, default: true]
  creado_en timestamptz [not null]
}

Table usuarios {
  id uuid [primary key]
  correo varchar [not null, unique]
  password_hash varchar [not null]
  nombre_completo varchar [not null]
  es_admin_plataforma boolean [not null, default: false]
  activo boolean [not null, default: true]
  creado_en timestamptz [not null]
}

Table miembros_empresa {
  id uuid [primary key]
  empresa_id uuid [not null, ref: > empresas.id]
  usuario_id uuid [not null, unique, ref: - usuarios.id]
  rol varchar [not null] // ADMIN | GESTOR | REVISOR | AUDITOR | PROVEEDOR
  cargo varchar [not null, default: '']
  activo boolean [not null, default: true]
  creado_en timestamptz [not null]
}

Table sesiones {
  id uuid [primary key]
  usuario_id uuid [not null, ref: > usuarios.id]
  empresa_id uuid [ref: > empresas.id] // NULL solo para PLATFORM_ADMIN
  rol varchar [not null] // PLATFORM_ADMIN | ADMIN | GESTOR | REVISOR | AUDITOR | PROVEEDOR
  token_hash bytea [not null, unique]
  expira_en timestamptz [not null]
  revocada_en timestamptz
  creado_en timestamptz [not null]
}
```

## 6. Relaciones explícitas

| Origen                        | Destino       | Cardinalidad | Regla de borrado | Motivo                                                                                     |
| ----------------------------- | ------------- | ------------ | ---------------- | ------------------------------------------------------------------------------------------ |
| `miembros_empresa.empresa_id` | `empresas.id` | `N:1`        | `RESTRICT`       | Una empresa agrupa a sus miembros operativos.                                              |
| `miembros_empresa.usuario_id` | `usuarios.id` | `1:1` (MVP)  | `RESTRICT`       | En el MVP, cada usuario pertenece a una sola empresa; escalable a `N:M` quitando `UNIQUE`. |
| `sesiones.usuario_id`         | `usuarios.id` | `N:1`        | `RESTRICT`       | Un usuario puede tener múltiples sesiones históricas o activas.                            |
| `sesiones.empresa_id`         | `empresas.id` | `N:0..1`     | `RESTRICT`       | Fija la empresa de la sesión; `NULL` solo para `PLATFORM_ADMIN`.                           |

## 7. Índices y restricciones

| Tabla              | Nombre / constraint               | Columnas / expresión                                                                                      | Tipo     | Motivo                                                                    |
| ------------------ | --------------------------------- | --------------------------------------------------------------------------------------------------------- | -------- | ------------------------------------------------------------------------- |
| `empresas`         | `empresas_rut_key`                | `rut`                                                                                                     | `unique` | Evitar empresas duplicadas por RUT.                                       |
| `usuarios`         | `usuarios_correo_key`             | `correo`                                                                                                  | `unique` | Login único por correo normalizado.                                       |
| `miembros_empresa` | `miembros_empresa_usuario_id_key` | `usuario_id`                                                                                              | `unique` | Regla MVP: 1 usuario = 1 membresía.                                       |
| `miembros_empresa` | `miembros_empresa_empresa_idx`    | `empresa_id`                                                                                              | `btree`  | Consultar miembros de una empresa.                                        |
| `miembros_empresa` | `miembros_empresa_rol_check`      | `rol IN ('ADMIN','GESTOR','REVISOR','AUDITOR','PROVEEDOR')`                                               | `check`  | Restringir roles operativos válidos.                                      |
| `sesiones`         | `sesiones_token_hash_key`         | `token_hash`                                                                                              | `unique` | Lookup rápido y único del token de sesión.                                |
| `sesiones`         | `sesiones_usuario_idx`            | `usuario_id`                                                                                              | `btree`  | Listar/revocar sesiones de un usuario.                                    |
| `sesiones`         | `sesiones_rol_check`              | `rol IN ('PLATFORM_ADMIN','ADMIN','GESTOR','REVISOR','AUDITOR','PROVEEDOR')`                              | `check`  | Consistencia de rol en sesión.                                            |
| `sesiones`         | `sesiones_contexto_valido`        | `(rol = 'PLATFORM_ADMIN' AND empresa_id IS NULL) OR (rol <> 'PLATFORM_ADMIN' AND empresa_id IS NOT NULL)` | `check`  | Impedir sesiones de plataforma con empresa o de empresa sin `empresa_id`. |

## 8. Diferencias respecto al modelo anterior (retirado)

| Elemento anterior                                                                         | Estado actual            | Acción                                                                                                    |
| ----------------------------------------------------------------------------------------- | ------------------------ | --------------------------------------------------------------------------------------------------------- |
| `proyecto`, `proceso`, `hito`, `documento`, `persona`, `horario`, `leyes`, `planificador` | Fuera de la base inicial | Se reemplazan por el modelo incremental de licitaciones/documentos en etapas posteriores.                 |
| `users.role` con `ADMIN` / `USER`                                                         | Reemplazado              | Roles explícitos: `PLATFORM_ADMIN` (vía `es_admin_plataforma` + sesión) y roles en `miembros_empresa`.    |
| Tablas separadas `organizaciones` / `proveedores` / `usuarios_proveedor`                  | Consolidado en MVP       | Se unifican en `empresas` + `miembros_empresa` para reducir complejidad inicial sin perder escalabilidad. |
| `audit_events` y políticas RLS                                                            | Diferido                 | Se incorporan en migración incremental posterior.                                                         |

## 9. Reglas de integridad

- Solo empresas con `es_mandante = true` pueden asignar roles internos (`ADMIN`, `GESTOR`, `REVISOR`, `AUDITOR`); `PROVEEDOR` puede asociarse a cualquier empresa activa.
- Prohibida la auto-invitación en licitaciones futuras (`empresa_mandante_id <> empresa_proveedora_id`).
- El sistema debe impedir dejar una organización mandante sin al menos un `ADMIN` activo (validado en capa de servicio/transacción al incorporar gestión de miembros).
- `password_hash` nunca se expone en respuestas HTTP ni logs.

## 10. Datos semilla / catálogos base

| Catálogo / semilla | Tabla                                           | Ambiente      | Motivo                                           |
| ------------------ | ----------------------------------------------- | ------------- | ------------------------------------------------ |
| Roles internos     | `miembros_empresa.rol`                          | dev/test/prod | `ADMIN`, `GESTOR`, `REVISOR`, `AUDITOR`.         |
| Rol externo        | `miembros_empresa.rol`                          | dev/test/prod | `PROVEEDOR`.                                     |
| Operador global    | `usuarios.es_admin_plataforma` + `sesiones.rol` | dev/test/prod | `PLATFORM_ADMIN` (provisión inicial controlada). |

## 11. Migraciones

1. Crear archivo `backend/db/migrations/NNNNN_nombre.sql` con bloques `-- +goose Up` y `-- +goose Down`.
2. Verificar compatibilidad con `tendersecure_app` (rol de aplicación) y el rol dueño de migraciones.
3. Probar subida y reversión en entorno limpio antes de abrir PR.
4. Actualizar este documento y registrar decisión en `docs/Adr/` si cambia el esquema.

## 12. Checklist de base de datos

- [x] Esquema base de identidad, empresas, roles y sesiones definido en español.
- [x] Claves foráneas, índices y constraints de contexto documentados.
- [x] Regla incremental documentada (1 usuario = 1 membresía en MVP, extensible).
- [ ] Migraciones posteriores de licitaciones, bóveda documental, RLS y `audit_events`.
````
# Modelo vigente de identidad MVP

La Etapa 0 simplificada implementa exactamente cuatro tablas base: `empresas`, `usuarios`, `miembros_empresa` y `sesiones`. Estas reemplazan el modelo preliminar de identidad para el alcance actual. La relación `usuarios -> miembros_empresa` es 1:0..1 mediante `UNIQUE (usuario_id)`; `sesiones.empresa_id` es nullable únicamente para `PLATFORM_ADMIN` y su consistencia se fuerza con `sesiones_contexto_valido`.

Quedan fuera de esta migración: RLS, auditoría, licitaciones, invitaciones, postulaciones y documentos.

