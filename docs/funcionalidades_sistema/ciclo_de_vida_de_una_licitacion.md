# Ciclo de Vida de una Licitación Privada — TenderSecure

> Documento funcional de reglas de negocio alineado con el diseño incremental del backend (`00002_licitaciones_base.sql`). Define los datos mínimos de configuración, el flujo de creación y publicación, los estados de la licitación, los estados de invitación/participación, los requisitos documentales ("Día Cero") y las reglas de control del proceso.

---

## 1. Principios del proceso

1. **Enfoque exclusivo en licitaciones privadas:** El proceso es por invitación directa del mandante a empresas específicas por RUT; no existe publicación abierta ni postulación espontánea.
2. **Convocatoria cerrada al publicar:** Tanto los requisitos documentales como la lista de empresas invitadas se configuran en `BORRADOR` y quedan congelados al pasar a `PUBLICADA` (no se pueden invitar nuevos proveedores ni alterar las reglas base tras publicar).
3. **Aislamiento y confidencialidad:** Ningún proveedor conoce qué otras empresas fueron invitadas ni el estado de sus expedientes. El `monto_estimado` solo es visible para proveedores si `monto_es_publico = true`.
4. **Adjudicación única:** Una licitación adjudicada selecciona a **una única empresa ganadora** (`empresa_adjudicada_id`) perteneciente al conjunto de empresas invitadas.
5. **Implementación incremental:** La Fase 2 cubre el ciclo de vida, invitaciones y requisitos base; la carga/revisión de archivos versionados entra en Fase 3 (`Gestion_Documental.md`) y la automatización por reloj + bitácora encadenada (`audit_events`) en Fase 4.

---

## 2. Datos mínimos de configuración y publicación

### Datos base de la licitación (`licitaciones`)

- **Código único** (`codigo`, ej. `LIC-2026-0001`).
- **Empresa mandante** (`empresa_mandante_id`, debe tener `es_mandante = true`) y **usuario creador** (`creado_por_id`).
- **Título** (`titulo`) y **descripción del alcance** (`descripcion`, donde también pueden detallarse cláusulas o condiciones generales).
- **Moneda** (`CLP`, `UF` o `USD`), **monto estimado** opcional (`monto_estimado`) y visibilidad (`monto_es_publico`).
- **Cronograma base:** `fecha_publicacion` (fijada al publicar), `fecha_cierre_ofertas` y `fecha_adjudicacion`.

### Requisitos mínimos para publicar (`BORRADOR` -> `PUBLICADA`)

El backend bloquea la publicación si no se cumplen las 3 validaciones mínimas:

1. Tener una **`fecha_cierre_ofertas` futura** (`fecha_cierre_ofertas > now()`).
2. Tener al menos **1 requisito documental** configurado en `licitacion_requisitos`.
3. Tener al menos **1 empresa proveedora** invitada en `licitacion_invitaciones`.

Al publicar, el sistema fija `fecha_publicacion = now()`, cambia el estado a `PUBLICADA` y bloquea la edición de datos base, requisitos e invitados.

---

## 3. Macro-estados de la licitación

El proceso avanza mediante **6 estados**:

- **Flujo principal:** `BORRADOR` -> `PUBLICADA` -> `EN_EVALUACION` -> `ADJUDICADA` -> `CERRADA`
- **Cierre anticipado / desierta:** desde `BORRADOR`, `PUBLICADA` o `EN_EVALUACION` se puede pasar a `CANCELADA`

| Estado              | Significado operativo                                    | Reglas de operación                                                                                                                                                                                                                           |
| :------------------ | :------------------------------------------------------- | :-------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| **`BORRADOR`**      | En configuración interna. Invisible para proveedores.    | `ADMIN` o `GESTOR` edita libremente datos base, agrega requisitos documentales e invita empresas por RUT.                                                                                                                                     |
| **`PUBLICADA`**     | Convocatoria activa y recepción de ofertas abierta.      | Visible solo para el equipo mandante y las empresas invitadas. **No se pueden agregar más proveedores ni editar requisitos.** Los proveedores aceptan o rechazan la invitación y preparan/envían sus documentos hasta `fecha_cierre_ofertas`. |
| **`EN_EVALUACION`** | Recepción cerrada; revisión de ofertas y requisitos.     | Se bloquean nuevos envíos iniciales de proveedores. Los `REVISOR`es asignados (y `ADMIN`/`GESTOR`) evalúan los requisitos cargados.                                                                                                           |
| **`ADJUDICADA`**    | Proceso con un único ganador seleccionado.               | Registra `empresa_adjudicada_id` y `fecha_adjudicacion`, y actualiza la invitación ganadora a `ADJUDICADA`.                                                                                                                                   |
| **`CERRADA`**       | Proceso finalizado y archivado.                          | **Solo lectura total** para todos los roles; disponible para consulta histórica y auditoría.                                                                                                                                                  |
| **`CANCELADA`**     | Proceso anulado o declarado desierto antes de adjudicar. | **Solo lectura total.** Estado terminal cuando el mandante detiene el proceso o no existen ofertas válidas para adjudicar.                                                                                                                    |

---

## 4. Estados de invitación y participación (`licitacion_invitaciones`)

Cada empresa invitada mantiene su propio estado dentro de la licitación, independiente de los demás oferentes:

| Estado               | Significado                                                                                              | Transiciones y efectos                                                                             |
| :------------------- | :------------------------------------------------------------------------------------------------------- | :------------------------------------------------------------------------------------------------- |
| **`INVITADO`**       | La empresa fue incorporada a la licitación por el mandante.                                              | Al publicarse la licitación, el `PROVEEDOR` puede aceptar o rechazar su participación.             |
| **`ACEPTADA`**       | El `PROVEEDOR` confirmó interés en participar.                                                           | Habilita la carga y envío de documentos mientras la licitación siga `PUBLICADA` y dentro de plazo. |
| **`RECHAZADA`**      | El `PROVEEDOR` declinó participar en el proceso.                                                         | Queda fuera de la recepción de ofertas y de la adjudicación.                                       |
| **`OFERTA_ENVIADA`** | El `PROVEEDOR` completó y envió formalmente sus documentos obligatorios antes de `fecha_cierre_ofertas`. | Pasa a evaluación al avanzar la licitación a `EN_EVALUACION`.                                      |
| **`ADJUDICADA`**     | Empresa seleccionada como ganadora única de la licitación.                                               | Estado final al pasar la licitación a `ADJUDICADA` / `CERRADA`.                                    |

### Reglas de invitación

- **Por empresa (RUT), no por persona:** el vínculo es `licitacion_id` + `empresa_proveedora_id` (`UNIQUE`), por lo que el expediente pertenece a la empresa proveedora aunque cambie su ejecutivo.
- **Sin auto-invitación:** restricción física en BD `empresa_mandante_id <> empresa_proveedora_id`.

---

## 5. Requisitos documentales y compuerta "Día Cero" (`licitacion_requisitos`)

Cada requisito exigido en la licitación se configura en `BORRADOR` con:

- **Categoría (`categoria`):** `ADMINISTRATIVO`, `TECNICO` o `ECONOMICO` (incluye garantías, formularios, certificados legales o propuestas).
- **Compuerta "Día Cero" (`nivel_dia_cero`):**
  - **Nivel `1` (Habilitación):** documentos legales/administrativos mínimos que habilitan al proveedor.
  - **Nivel `2` (Oferta):** documentos técnicos o económicos de fondo.
- **Control:** `es_obligatorio` (`true`/`false`), `requiere_vigencia` (`true`/`false`), `orden` y `revisor_asignado_id` opcional (debe pertenecer a la misma empresa mandante).

### Comportamiento documental (Fase 3 — `Gestion_Documental.md`)

Cuando se incorpore el módulo de documentos versionados (R2 + SHA-256), cada entrega por requisito transitará por los estados `PENDIENTE`, `CARGADO`, `OBSERVADO`, `APROBADO`, `RECHAZADO` y `VENCIDO`, sin sobrescribir ni borrar versiones previas.

---

## 6. Permisos por rol en el ciclo de vida

| Rol                    | Acciones permitidas sobre la licitación                                                                                                                                                       |
| :--------------------- | :-------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| **`ADMIN` / `GESTOR`** | Crear, editar en `BORRADOR`, configurar requisitos, invitar proveedores, publicar, avanzar estados (`EN_EVALUACION`, `ADJUDICADA`, `CERRADA`, `CANCELADA`).                                   |
| **`REVISOR`**          | Consultar las licitaciones de su empresa y evaluar los requisitos que le fueron asignados (`revisor_asignado_id`).                                                                            |
| **`AUDITOR`**          | Acceso transversal de **solo lectura** a licitaciones, requisitos e invitaciones de su empresa mandante.                                                                                      |
| **`PROVEEDOR`**        | Consultar únicamente las licitaciones donde su empresa está en `licitacion_invitaciones` (sin ver otros oferentes ni montos reservados) y responder su invitación (`ACEPTADA` / `RECHAZADA`). |
| **`PLATFORM_ADMIN`**   | **Sin acceso** (neutralidad estricta; no consulta ni modifica licitaciones de clientes).                                                                                                      |

---

## 7. Reglas de integridad y evolución incremental

### Aplicadas desde Fase 2 (MVP)

1. **Cronología válida:** `fecha_cierre_ofertas > fecha_publicacion` validado por constraint en BD y en la capa de servicio.
2. **Transiciones estrictas:** el `service` valida que las transiciones de estado respeten el flujo definido (no se puede volver a `BORRADOR` una vez `PUBLICADA`, ni editar una licitación en `CERRADA` o `CANCELADA`).
3. **Adjudicación válida:** solo se permite adjudicar a una empresa presente en `licitacion_invitaciones` de esa misma licitación (y en Fase 3, únicamente si tiene el 100 % de los requisitos obligatorios aprobados y vigentes).
4. **Anti-enumeración:** cualquier intento de acceder a una licitación de otra empresa (o a la que el proveedor no fue invitado) responde `404 Not Found`.

### Diferidas a Fases 3 y 4 (sin cambiar las tablas base)

- **Fase 3 (`documentos`):** carga a Cloudflare R2 (`staging/` -> `vault/`), versionado inmutable, flujo de observaciones/subsanación y bloqueo de adjudicación si algún documento obligatorio está pendiente o vencido.
- **Fase 4 (`auditoria` y `recordatorios`):** registro atómico en bitácora encadenada (`audit_events` + recibos Ed25519), cierre automático por reloj al vencer `fecha_cierre_ofertas`, alertas de vencimiento documental y RLS en PostgreSQL.
