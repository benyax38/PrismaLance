# DB Diagram — Modelo de datos
 
> Plantilla reutilizable para documentar el modelo lógico y físico de base de datos. Puede usarse con DBML, Mermaid ERD o SQL comentado. La fuente de verdad debe ser explícita: este archivo puede ser objetivo de diseño, espejo de migraciones o ambas cosas si se separan bien.
 
## 1. Propósito del modelo
 
Este documento describe la estructura de datos necesaria para soportar el producto definido en [PRD.md](PRD.md): trazabilidad de los documentos de licitaciones. El modelo representa proyectos con sus procesos, hitos, documentos y personas encargadas, creados por usuarios del sistema.
 
| Campo | Definición |
| --- | --- |
| Motor de base de datos | `PostgreSQL` |
| ORM / Query layer | `pgx + sqlc` (según [Architecture.md](Architecture.md), ADR-005; la versión anterior de este documento decía GORM, confirmar con el equipo) |
| Estrategia de migraciones | Migraciones SQL versionadas con goose (propuesta de [Architecture.md](Architecture.md)) |
| Estado del documento | `Objetivo` |
 
## 2. Convenciones
 
- Tablas en `snake_case`, en singular. Excepción: `users`, que ya está así en el diagrama (unificar o dejar la excepción documentada).
- Claves primarias: `id integer`. `persona` usa `id_persona` (ver sección 8).
- Foreign keys con constraint física obligatoria salvo justificación.
- Campos de auditoría estándar: hoy existe `creacion` en `users` y `proyecto`, y `fecha_creacion` en `documento`. Falta unificar nombres y agregar `updated_at` y `created_by` `[por definir]`.
- Soft delete: `[por definir]`. Propuesta: no borrar documentos ni hitos con historial.
- Timestamps en UTC `[propuesta]`.
- Dinero: no aplica, el modelo actual no guarda montos.
 
## 3. Glosario de entidades
 
| Entidad | Descripción | Dueño funcional |
| --- | --- | --- |
| `users` | Usuarios del sistema. Tienen un rol (`role`) y crean proyectos. | Gestión de usuarios |
| `proyecto` | Contenedor principal de trabajo creado por un usuario, con título, estado y fecha de creación. Representa la licitación o el proceso de contratación `[por confirmar]`. | Gestión de licitaciones |
| `proceso` | Parte de un proyecto que agrupa a las personas involucradas y sus hitos `[por confirmar qué representa: etapa, proveedor u otro]`. | Seguimiento de procesos |
| `hito` | Hito con fecha de inicio y de fin dentro de un proceso, con una persona encargada y documentos asociados. | Seguimiento de plazos |
| `documento` | Documento con tipo, descripción, fecha de creación y fecha de expiración (vigencia). | Gestión documental |
| `persona` | Persona identificada por RUT y con un estado (activa o inactiva). Participa en procesos y puede ser la encargada de un hito. | Gestión de personas |
 
> Las descripciones de `proyecto`, `proceso` y `persona` se infirieron de los nombres y de los comentarios del diagrama. Hay que confirmar con el equipo qué representa cada una.

### Modelo lógico según las reglas de negocio

Entidades que exigen las reglas del [PRD.md](PRD.md) (sección 5 y RN-1 a RN-6). Todavía no están en el DBML de la sección 5; las diferencias están en la sección 8.

| Entidad | Datos que exige el negocio | Relaciones |
| --- | --- | --- |
| Organización mandante (tenant) | RUT, razón social, plan, estado (activa o suspendida) | Tiene muchos usuarios internos y muchas licitaciones |
| Operador de plataforma | Rol `PLATFORM_ADMIN` | No pertenece a ninguna organización ni empresa proveedora |
| Usuario interno | Rol único, cargo (texto libre, solo informativo), estado (activo o desactivado) | Pertenece a una sola organización |
| Empresa proveedora | RUT (identificador único), razón social, cuenta con correo y contraseña | Participa en licitaciones de varias organizaciones |
| Licitación | Folio, título, descripción del alcance, tipo, categoría o rubro (opcional), macro-estado, fechas del cronograma, consultas activas (sí/no), revisión temprana (sí/no), motivo de cierre | Pertenece a una organización |
| Responsable de licitación | — | Usuario interno `N:M` licitación |
| Requisito documental | Ver los tres niveles, más abajo | Pertenece a una licitación; revisor asignado opcional |
| Invitación | RUT, correo, nombre de referencia (opcional), fecha de expiración, estado, motivo (revocación o declinación) | Pertenece a una licitación; al aceptarse crea una postulación |
| Postulación (expediente) | Micro-estado, fecha de envío, declaración de responsabilidad, motivo de descalificación | Une una empresa proveedora con una licitación; nace de una invitación `ACEPTADA` |
| Documento de la postulación | Estado y versión vigente | Une una postulación con un requisito; tiene muchas versiones |
| Versión de documento | Ver los tres niveles, más abajo | Pertenece a un documento; inmutable |
| Revisión (veredicto) | Veredicto, comentario, quién revisó, su rol y su cargo, fecha y hora | Pertenece a una versión específica |
| Consulta y aclaración | Pregunta, respuesta, fecha de publicación | Pertenece a una licitación; quien preguntó no se muestra a los demás |
| Evento de auditoría | Usuario, rol, cargo, acción, motivo, fecha y hora | Pertenece a una organización; los de `PLATFORM_ADMIN` están por definir |

#### Requisito, documento y versión

Para evitar sobrescrituras y mantener trazabilidad granular, la gestión documental opera en tres niveles relacionados:

1. **Requisito documental (definido por el `GESTOR` en la licitación):**
   - Nombre y descripción de lo que se exige.
   - **Obligatoriedad ("Día Cero"):** indica si bloquea el envío y la habilitación de la postulación.
   - **Control de vigencia:** indica si exige fecha de vencimiento y, opcionalmente, una fecha mínima de validez requerida (por defecto, la fecha de cierre de recepción).
   - **Firma externa:** indica si el documento debe venir firmado externamente (ej. notaría, certificado oficial o FEA externa).
   - **Formatos permitidos:** por defecto PDF (y opcionalmente imágenes PNG/JPG).
   - **Revisor asignado (opcional):** trabajador interno específico responsable de validar este requisito. Si no se asigna, puede revisarlo cualquier responsable de la licitación.

2. **Documento de la postulación (el "casillero" del proveedor):**
   - Vincula una `Postulación` con un `Requisito documental`.
   - Mantiene el **estado actual** del requisito (`PENDIENTE`, `CARGADO`, `OBSERVADO`, `APROBADO`, `RECHAZADO`, `VENCIDO`) y apunta siempre a la **versión vigente** más reciente.

3. **Versiones del documento (inmutables):**
   - Cada archivo subido por el proveedor genera una versión numerada secuencialmente (`v1`, `v2`...).
   - Registra: nombre original del archivo, peso, formato, huella criptográfica única (hash de integridad), fecha de vigencia declarada (si aplica), usuario que subió y fecha/hora exacta.
   - Cada veredicto de revisión (observación, aprobación o rechazo) queda vinculado a una **versión específica**, no de forma genérica al requisito.

#### Valores permitidos de estados y catálogos

El significado y las transiciones de cada estado están en el [PRD.md](PRD.md).

| Campo | Valores | Reglas |
| --- | --- | --- |
| Rol | `PLATFORM_ADMIN`, `ADMIN`, `GESTOR`, `REVISOR`, `AUDITOR`, `PROVEEDOR` | PRD, sección 5 |
| Tipo de licitación | `SERVICIOS`, `OBRAS`, `SUMINISTRO`, `ARRIENDO`, `OTRO` | RN-2 |
| Estado de la licitación | `BORRADOR`, `ABIERTA`, `EN_EVALUACION`, `ADJUDICADA`, `DESIERTA`, `CANCELADA` | RN-2 |
| Estado de la invitación | `PENDIENTE`, `ACEPTADA`, `DECLINADA`, `EXPIRADA`, `REVOCADA` | RN-3 |
| Estado de la postulación | `EN_CARGA`, `ENVIADA`, `FUERA_DE_PLAZO`, `EN_REVISION`, `CON_OBSERVACIONES`, `HABILITADA`, `DESCALIFICADA`, `ADJUDICADA`, `NO_ADJUDICADA` | RN-4 |
| Estado del documento | `PENDIENTE`, `CARGADO`, `OBSERVADO`, `APROBADO`, `RECHAZADO`, `VENCIDO` | RN-5 |
 
## 4. Estado del esquema
 
| Entidad / módulo | Estado | Notas |
| --- | --- | --- |
| Usuarios y proyectos (`users`, `proyecto`) | Diseñado | Falta unificar los campos de auditoría. `proyecto.n_empleados` viene del modelo anterior. |
| Procesos e hitos (`proceso`, `hito`) | Diseñado | Hay relaciones con errores, ver sección 8. |
| Documentos (`documento`) | Diseñado | Sin versiones, estado de revisión ni archivo asociado. |
| Personas (`persona`) | Diseñado | Sin nombre ni correo. La relación con procesos debe corregirse. |
| Empresa (tenant), licitación, requisitos, invitación, postulación, versiones, revisiones, consultas y bitácora de auditoría | Modelo lógico | Definidas en la sección 3; faltan sus tablas en el DBML. Las exigen [Architecture.md](Architecture.md) y el RF02 del PRD. |
 
## 5. Diagrama DBML
 
> Mantén este bloque como modelo objetivo o sincronízalo con migraciones. Si existen diferencias, documentarlas en la sección 8.
 
```dbml
// Use DBML to define your database structure
// Docs: https://dbml.dbdiagram.io/docs
 
Project ElMasMejor {
  tipo_base_datos: 'PostgreSQL'
  Note: 'El proyecto más mejor a.k.a PrismaLance'
}
 
Table proceso {
  id integer [primary key]
  lista_persona_id integer [not null, unique]
  proyecto_id integer [not null]
}
 
Table hito {
  id integer [primary key]
  proceso_id integer [not null]
  documento_id integer [not null, unique]
  persona_id integer [not null, unique]
  fecha_inicio timestamp [not null]
  fecha_fin timestamp [not null]
}
 
Table documento {
  id integer [primary key]
  fecha_creacion timestamp [not null]
  fecha_expiracion timestamp [not null]
  tipo_documento varchar [not null]
  descripcion varchar [not null] 
}
 
Table persona {
  id_persona integer [primary key]
  rut varchar [not null]
  estado bool
}
 
Table users {
  id integer [primary key]
  username varchar [not null]
  role varchar [not null]
  creacion timestamp
}
 
Table proyecto {
  id integer [primary key]
  titulo varchar [not null]
  n_empleados integer [not null]
  user_id integer [not null]
  status varchar
  creacion timestamp
}
 
// Un usuario puede tener muchos proyectos
Ref: users.id < proyecto.user_id
 
// Un proyectos puede tener muchos procesos
Ref: proyecto.id < proceso.proyecto_id
 
// Un proceso tiene múltiples personas
Ref: persona.id_persona < proceso.lista_persona_id
 
// Un proceso tiene muchos hitos
Ref: proceso.id < hito.id
 
// Un hito tiene una persona encargada
Ref: hito.id < persona.id_persona
 
// Un hito puede tener muchos documentos
Ref: hito.id < documento.id
 
```
 
## 6. Relaciones explícitas
 
Usa esta tabla para revisar integridad referencial sin depender sólo del diagrama visual. Describe la intención de los comentarios del diagrama. Las reglas de borrado son una propuesta: se usa `RESTRICT` para no perder historial. Donde el código del diagrama no coincide con la intención, se indica en la sección 8.
 
| Origen | Destino | Cardinalidad | Regla de borrado | Motivo |
| --- | --- | --- | --- | --- |
| `proyecto.user_id` | `users.id` | `N:1` | `RESTRICT` | Un usuario puede tener muchos proyectos. |
| `proceso.proyecto_id` | `proyecto.id` | `N:1` | `RESTRICT` | Un proyecto puede tener muchos procesos. |
| `proceso` ↔ `persona` | — | `N:M` | `RESTRICT` | Un proceso tiene varias personas. Requiere una tabla intermedia (sección 8). |
| `hito.proceso_id` | `proceso.id` | `N:1` | `RESTRICT` | Un proceso tiene muchos hitos. El `Ref` del diagrama apunta a `hito.id` (sección 8). |
| `hito.persona_id` | `persona.id_persona` | `N:1` | `RESTRICT` | Un hito tiene una persona encargada, y una persona puede tener varios hitos. El `Ref` del diagrama está invertido (sección 8). |
| `documento.hito_id` (propuesta) | `hito.id` | `N:1` | `RESTRICT` | Un hito puede tener muchos documentos. Hoy el diagrama pone `documento_id` en `hito` (sección 8). |
 
## 7. Índices y restricciones
 
La columna "Motivo" indica si el elemento ya existe en el diagrama o es una propuesta.
 
| Tabla | Índice / constraint | Columnas | Tipo | Motivo |
| --- | --- | --- | --- | --- |
| `users` | `users_username_unique` | `username` | `unique` | Evitar cuentas duplicadas. Propuesta. |
| `persona` | `persona_rut_unique` | `rut` | `unique` | Una persona no debe repetirse. Propuesta. |
| `proyecto` | `proyecto_user_id_idx` | `user_id` | `btree` | Listar los proyectos de un usuario. Propuesta. |
| `proceso` | `proceso_proyecto_id_idx` | `proyecto_id` | `btree` | Listar los procesos de un proyecto. Propuesta. |
| `hito` | `hito_proceso_id_idx` | `proceso_id` | `btree` | Listar los hitos de un proceso. Propuesta. |
| `hito` | `hito_persona_id_idx` | `persona_id` | `btree` | Consultar los hitos de una persona (sin `unique`). Propuesta. |
| `documento` | `documento_fecha_expiracion_idx` | `fecha_expiracion` | `btree` | Panel y alertas de vencimiento. Propuesta. |
| `hito` | `hito_fechas_check` | `fecha_fin >= fecha_inicio` | `check` | Evitar hitos con fechas inconsistentes. Propuesta. |
| `documento` | `documento_vigencia_check` | `fecha_expiracion > fecha_creacion` | `check` | Evitar vigencias inválidas. Propuesta. |
| `proceso` | (en el diagrama) | `lista_persona_id` | `unique` | Existe hoy; debe quitarse (sección 8). |
| `hito` | (en el diagrama) | `documento_id` | `unique` | Existe hoy; debe quitarse (sección 8). |
| `hito` | (en el diagrama) | `persona_id` | `unique` | Existe hoy; debe quitarse (sección 8). |
 
## 8. Diferencias entre modelo objetivo y esquema físico
 
Todavía no hay esquema físico (migraciones). La columna "Actual" describe lo que dice hoy el código DBML de la sección 5.
 
| Elemento | Modelo objetivo | Actual (código DBML) | Acción |
| --- | --- | --- | --- |
| `proceso` ↔ `persona` | Un proceso tiene muchas personas (`N:M`). | `proceso.lista_persona_id` único (una sola persona por proceso) y `Ref: persona.id_persona < proceso.lista_persona_id` (una persona con muchos procesos). | Crear la tabla `proceso_persona (proceso_id, persona_id)` con PK compuesta y quitar `lista_persona_id`. |
| `hito` → `proceso` | `hito.proceso_id` referencia a `proceso.id`. | `Ref: proceso.id < hito.id`, que apunta a la PK de `hito`. | Cambiar a `Ref: proceso.id < hito.proceso_id`. |
| `hito` → `persona` | Un hito tiene una persona encargada y una persona puede tener varios hitos. | `hito.persona_id` único y `Ref: hito.id < persona.id_persona` (dirección invertida). | Quitar `unique` y usar `Ref: persona.id_persona < hito.persona_id`. |
| `hito` ↔ `documento` | Un hito tiene muchos documentos. | `hito.documento_id` único (un documento por hito) y `Ref: hito.id < documento.id`. | Mover la FK a `documento.hito_id`, o usar una tabla `hito_documento` si un documento sirve a varios hitos, y quitar `hito.documento_id`. |
| `proyecto.n_empleados` | No se usa en el producto actual. | Existe y es `not null`. | Eliminar o redefinir. Viene del modelo anterior (planificador). |
| Nombre de la PK de `persona` | `id`, como en las demás tablas. | `id_persona`. | Renombrar o documentar la excepción. |
| Empresa (tenant) | `tenant_id` en las tablas y Row-Level Security (ADR-003 de [Architecture.md](Architecture.md)). | No existe. | Agregar la tabla de empresas y `tenant_id`. |
| Versiones de documento | Cada versión inmutable con su hash SHA-256 y su archivo en MinIO (ADR-010). | `documento` no tiene versiones, hash ni referencia al archivo. | Diseñar `document_versions`. |
| Bitácora de auditoría | Tabla append-only con hash encadenado (RF02, ADR-007). | No existe. | Diseñar la tabla de eventos. |
| Estado de revisión | Cada documento tiene uno de los 6 estados de la sección 3, y cada veredicto queda ligado a la versión evaluada con quién la revisó. | No existe. | Agregar el estado y la tabla de revisiones. |
| Proveedor invitado | Un proveedor con cuenta propia (RUT único) acepta una invitación, sube documentos en su postulación y solo ve lo suyo. Puede participar con varias organizaciones. | No existe. | Diseñar empresa proveedora, invitación y postulación. |
| Licitación | Folio, tipo, macro-estado y cronograma según la sección 3. | Lo más cercano es `proyecto`, con `titulo` y `status` libre. | Confirmar si `proyecto` pasa a ser la licitación y agregar lo que falta. |
| Requisitos documentales | Cada licitación define sus requisitos, con obligatoriedad, vigencia, firma externa, formatos y revisor opcional. | No existe. | Diseñar la tabla de requisitos y ligarla al documento. |
| Responsables de licitación | Usuarios internos `N:M` licitaciones. | `proyecto.user_id` admite un solo usuario. | Crear la tabla intermedia. |
| Rol y cargo del usuario | Un rol fijo por usuario interno y un cargo informativo. | `users.role` es texto libre y no hay cargo. | Restringir `role` a los valores de la sección 3 y agregar el cargo. |
| Consultas y aclaraciones | Preguntas y respuestas por licitación. | No existe. | Diseñar la tabla. |
| Tablas del modelo anterior | `horario`, `bloqueHorario`, `leyes`, `horario_ley` y `planificador` ya no están. | Retiradas del diagrama. | Sin acción. Confirmar que no queden referencias en el código. |
 
## 9. Reglas de integridad
 
- Un hito siempre pertenece a un proceso, y un proceso siempre pertenece a un proyecto (FKs `not null`).
- `hito.fecha_fin` debe ser mayor o igual que `hito.fecha_inicio`.
- `documento.fecha_expiracion` debe ser posterior a `documento.fecha_creacion`.
- Una persona inactiva (`estado = false`) no puede asignarse a nuevos hitos. Propuesta.
- Un documento no se sobrescribe ni se borra: una versión nueva crea un registro nuevo (ADR-010). Propuesta; requiere el diseño de versiones.
- Un usuario solo ve los proyectos de su empresa, garantizado por Row-Level Security en la base de datos. Propuesta; requiere `tenant_id`.

Reglas que vienen del [PRD.md](PRD.md) y requieren el modelo lógico de la sección 3:

- El folio de una licitación es único dentro de su organización.
- El RUT identifica de forma única a una empresa proveedora.
- Una organización siempre conserva al menos un `ADMIN` activo.
- Una licitación necesita al menos un responsable y un requisito obligatorio para pasar a `ABIERTA`.
- Las fechas cumplen `apertura < cierre_consultas (si aplica) < cierre_recepcion < cierre_evaluacion <= fecha_estimada_adjudicacion`.
- La expiración de una invitación no puede ser posterior a `cierre_recepcion`.
- Una postulación solo existe si su invitación está `ACEPTADA`.
- Un documento es único por postulación y requisito, y sus versiones se numeran en secuencia (`v1`, `v2`...).
- La misma huella de archivo no puede repetirse en dos requisitos de una misma postulación.
- Una licitación `ADJUDICADA` tiene exactamente una postulación ganadora, que estaba `HABILITADA`.
- Una licitación `ADJUDICADA`, `DESIERTA` o `CANCELADA` no admite cambios.
 
## 10. Datos semilla
 
| Semilla | Tabla | Ambiente | Motivo |
| --- | --- | --- | --- |
| Roles: los 6 de la sección 3 | `users.role` | dev/test/prod | Control de acceso (PRD). Valores permitidos mediante un `check` o una tabla `roles`. |
| Estados de licitación: los 6 macro-estados de la sección 3 | `proyecto.status` | dev/test/prod | Panel de licitaciones por estado (PRD, RN-2). |
| Tipos de licitación: los 5 de la sección 3 | Por diseñar | dev/test/prod | Clasificación obligatoria de la licitación (PRD, RN-2). |
| Tipos de documento: balance, F-29, certificado de cotizaciones, certificado de la Inspección del Trabajo, certificado de vigencia de poderes, certificaciones técnicas (FDA, ISO, ISP) | `documento.tipo_documento` | dev/test | Documentos que mencionaron E-02 y E-04. Catálogo por definir; hoy es un `varchar` libre. |
 
## 11. Migraciones
 
Las migraciones se escriben en SQL con goose, e incluyen las políticas RLS y los triggers de la bitácora (propuesta de [Architecture.md](Architecture.md)).
 
### Nueva tabla
 
1. Crear migración.
2. Agregar tabla con PK y timestamps.
3. Agregar constraints e índices.
4. Agregar FKs físicas.
5. Agregar rollback si la estrategia lo exige.
6. Agregar prueba de migración o smoke test.
7. Actualizar este documento.
 
### Cambio de columna
 
1. Verificar datos existentes.
2. Hacer migración compatible hacia adelante.
3. Rellenar datos si aplica.
4. Recién después aplicar `NOT NULL` o constraints estrictas.
5. Actualizar modelos, DTOs y contratos.
 
## 12. Checklist de base de datos
 
- [ ] Todas las entidades del PRD tienen representación clara o justificación para no tenerla. *(Están en el modelo lógico de la sección 3; faltan sus tablas en el DBML.)*
- [ ] Las claves foráneas están declaradas explícitamente. *(Hay `Ref`, pero cuatro están mal, ver sección 8.)*
- [ ] Hay índices para búsquedas frecuentes y constraints de unicidad. *(Propuestos en la sección 7; faltan en el diagrama.)*
- [ ] Las reglas críticas no dependen sólo del frontend.
- [x] El modelo objetivo y el esquema físico no se contradicen sin explicación. *(Las diferencias están en la sección 8.)*
- [x] Los datos semilla están documentados. *(El catálogo de tipos de documento sigue por definir.)*
- [ ] Las migraciones son reversibles o tienen plan de recuperación. *(Aún no hay migraciones.)*
 
