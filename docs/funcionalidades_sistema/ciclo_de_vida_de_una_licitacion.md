# Ciclo de Vida de una Licitación Privada — TenderSecure

> Documento funcional de reglas de negocio alineado con el estado actual del MVP (`00002_licitaciones_base.sql`, `LicitacionService`, `LicitacionRepository` y ADR 004). Define los datos mínimos de configuración, el flujo de creación y publicación, los estados de la licitación, los estados de invitación/participación, los requisitos documentales ("Día Cero") y el alcance diferido de seguridad.

---

## 1. Principios del proceso

1. **Enfoque exclusivo en licitaciones privadas B2B:** El proceso opera por invitación directa del mandante a empresas específicas por RUT; no existe publicación abierta ni postulación espontánea. _(Nota: a diferencia del régimen público de la Ley N.º 19.886, en el modo privado B2B no se exige un mínimo legal de 3 invitados ni resolución administrativa previa; basta con al menos 1 proveedor invitado para habilitar la publicación)._
2. **Convocatoria cerrada al publicar:** Tanto los requisitos documentales como la lista de empresas invitadas se configuran en `BORRADOR` y quedan congelados al pasar a `PUBLICADA` (no se pueden invitar nuevos proveedores ni alterar las reglas base tras publicar).
3. **Confidencialidad parcial en MVP:** El `monto_estimado` se condiciona a `monto_es_publico` en la consulta por proveedor. Sin embargo, el enmascaramiento de `empresa_adjudicada_id` para proveedores no ganadores y el aislamiento estricto entre tenants quedan pendientes hasta incorporar Auth/RBAC y filtros de sesión.
4. **Adjudicación única con trazabilidad:** Una licitación adjudicada selecciona a **una única empresa ganadora** (`empresa_adjudicada_id`) perteneciente a las invitaciones del proceso (`licitaciones_ganador_invitado_fk`). Solo la invitación del ganador pasa a `ADJUDICADA`; el resto de los participantes conserva su estado histórico (`ACEPTADA`, `RECHAZADA`, `INVITADO`).
5. **Implementación incremental:** La Fase 2 cubre el ciclo de vida, invitaciones, requisitos base y blindaje relacional; la carga/revisión de archivos versionados entra en Fase 3 (`Gestion_Documental.md`) y la automatización por reloj, RLS y bitácora encadenada (`audit_events`) en Fase 4.

---

## 2. Datos mínimos de configuración y publicación

### Datos base de la licitación (`licitaciones`)

- **Código único** (`codigo`, autogenerado con formato `LIC-YYYY-XXXXXX`).
- **Empresa mandante** (`empresa_mandante_id`) y **usuario creador** (`creado_por_id`).
- **Título** (`titulo`, obligatorio) y **descripción del alcance** (`descripcion`, opcional).
- **Moneda** (`CLP`, `UF` o `USD`, por defecto `CLP`), **monto estimado** opcional y visibilidad (`monto_es_publico`).
- **Cronograma base:** `fecha_publicacion` (fijada al publicar), `fecha_cierre_ofertas` y `fecha_adjudicacion` (sujetas a `licitaciones_fechas_validas`).

### Requisitos mínimos para publicar (`BORRADOR` -> `PUBLICADA`)

El backend bloquea la publicación si no se cumplen las validaciones mínimas:

1. Tener una **`fecha_cierre_ofertas` futura** (`fecha_cierre_ofertas > now()`).
2. Tener al menos **1 requisito documental** configurado en `licitacion_requisitos`.
3. Tener al menos **1 empresa proveedora** invitada en `licitacion_invitaciones`.

Al publicar, el sistema fija `fecha_publicacion = now()`, cambia el estado a `PUBLICADA` y bloquea la edición de datos base, requisitos e invitados.

---

## 3. Macro-estados de la licitación

El proceso avanza mediante **6 estados**:

- **Flujo principal:** `BORRADOR` -> `PUBLICADA` -> `EN_EVALUACION` -> `ADJUDICADA` -> `CERRADA`
- **Cierre anticipado / desierta:** desde `BORRADOR`, `PUBLICADA` o `EN_EVALUACION` se puede pasar a `CANCELADA`

| Estado              | Significado operativo                      | Reglas de operación (MVP / objetivo)                                                                                                 |
| :------------------ | :----------------------------------------- | :----------------------------------------------------------------------------------------------------------------------------------- |
| **`BORRADOR`**      | En configuración interna.                  | Permite `UpdateDraft`, `AddRequisito` e `InviteProveedor` por RUT.                                                                   |
| **`PUBLICADA`**     | Convocatoria activa.                       | Bloquea edición de datos base, requisitos y nuevas invitaciones. Los proveedores responden su invitación (`ACEPTADA` / `RECHAZADA`). |
| **`EN_EVALUACION`** | Recepción cerrada; revisión en curso.      | Cierra cambios de invitación/configuración previa a la decisión.                                                                     |
| **`ADJUDICADA`**    | Proceso con un único ganador seleccionado. | Registra `empresa_adjudicada_id` y `fecha_adjudicacion` en transacción y marca como `ADJUDICADA` solo la invitación ganadora.        |
| **`CERRADA`**       | Proceso finalizado y archivado.            | Estado de cierre posterior a `ADJUDICADA` para consulta histórica.                                                                   |
| **`CANCELADA`**     | Proceso anulado o sin adjudicación.        | Estado terminal alternativo desde estados previos a la adjudicación.                                                                 |

---

## 4. Estados de invitación y participación (`licitacion_invitaciones`)

Cada empresa invitada mantiene su propio estado dentro de la licitación; la adjudicación no sobrescribe las respuestas históricas de los demás oferentes:

| Estado               | Significado                                                              | Transiciones y efectos                                                                  |
| :------------------- | :----------------------------------------------------------------------- | :-------------------------------------------------------------------------------------- |
| **`INVITADO`**       | Empresa incorporada por RUT mientras la licitación estaba en `BORRADOR`. | Habilita respuesta del proveedor una vez publicada.                                     |
| **`ACEPTADA`**       | Proveedor confirmó interés en participar.                                | Se mantiene intacta si el proveedor no resulta adjudicado.                              |
| **`RECHAZADA`**      | Proveedor declinó participar.                                            | Se mantiene intacta para auditoría; queda fuera de la adjudicación.                     |
| **`OFERTA_ENVIADA`** | Estado previsto para envío formal de oferta/documentos (Fase 3).         | Transición reservada para la etapa documental.                                          |
| **`ADJUDICADA`**     | Empresa ganadora única seleccionada en la adjudicación.                  | Asignada únicamente a `empresa_adjudicada_id` dentro de la transacción de adjudicación. |

### Reglas de invitación

- **Por empresa (RUT), no por persona:** vínculo único `licitacion_id` + `empresa_proveedora_id`.
- **Sin auto-invitación ni cruce multi-tenant:** bloqueado en servicio y respaldado por `empresa_mandante_id <> empresa_proveedora_id` y `licitacion_inv_mandante_fk`.

---

## 5. Requisitos documentales y clasificación "Día Cero" (`licitacion_requisitos`)

Cada requisito exigido en la licitación se configura en `BORRADOR` con:

- **Categoría (`categoria`):** normalizada con `upper(btrim(categoria))` en persistencia (ej. `LEGAL`, `FINANCIERO`, `TECNICO`, `ECONOMICO`, `LABORAL`).
- **Clasificación "Día Cero" (`nivel_dia_cero`):** nivel `1` (habilitación) o `2` (oferta/fondo), con valor por defecto si se omite.
- **Control:** `nombre`, `descripcion`, `es_obligatorio`, `requiere_vigencia`, `orden` y `revisor_asignado_id` opcional.

---

## 6. Permisos por rol (objetivo — pendiente de middleware en MVP)

> En el MVP actual, los endpoints de `/api/v1/licitaciones` y `/api/v1/usuarios` reciben identificadores explícitos sin middleware de sesión ni RBAC. La matriz siguiente define el contrato objetivo para el issue de seguridad:

| Rol                    | Acciones objetivo                                                                        |
| :--------------------- | :--------------------------------------------------------------------------------------- |
| **`ADMIN` / `GESTOR`** | Crear, editar en `BORRADOR`, configurar requisitos, invitar, publicar y avanzar estados. |
| **`REVISOR`**          | Consultar licitaciones de su empresa y evaluar requisitos asignados.                     |
| **`AUDITOR`**          | Lectura transversal de licitaciones, requisitos e invitaciones de su mandante.           |
| **`PROVEEDOR`**        | Consultar licitaciones donde está invitado y responder su invitación.                    |
| **`PLATFORM_ADMIN`**   | Sin acceso a licitaciones operativas de clientes.                                        |

---

## 7. Reglas de integridad y evolución incremental

### Aplicadas en el MVP (`00002_licitaciones_base.sql` + `LicitacionService`)

1. **Coherencia de adjudicación y fechas:** `licitaciones_adjudicacion_coherente`, `licitaciones_ganador_invitado_fk` y `licitaciones_fechas_validas`.
2. **Transiciones controladas:** validación de máquina de estados y mapeo explícito de errores SQL (`23505`, `23503`, `23514`, `22P02`, `pgx.ErrNoRows`).
3. **Trazabilidad no destructiva:** la adjudicación no altera a `ACEPTADA` ni a `RECHAZADA`.

### Diferidas a Fases 3 y 4

- **Auth, RBAC y enmascaramiento de ganador:** middleware de sesión/roles y proyección restringida de `empresa_adjudicada_id` en `ListByProveedor`.
- **Fase 3 (`documentos`):** carga a R2, versionado inmutable y bloqueo de adjudicación por requisitos pendientes/vencidos.
- **Fase 4 (`auditoria` y `recordatorios`):** `audit_events` encadenados, cierres automáticos por reloj y RLS en PostgreSQL.
