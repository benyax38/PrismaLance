# Gestión Documental, Versionado y Trazabilidad — TenderSecure

> Documento funcional de reglas de negocio alineado con `Ciclo_Vida_Licitacion.md`, `Architecture.md` y el modelo incremental (`00002_licitaciones_base.sql` + Fase 3 de documentos). Define cómo se configuran, cargan, validan, versionan, firman y auditan los documentos en una licitación privada.

---

## 1. Principios de gestión documental

1. **Integridad de origen:** Únicamente el `PROVEEDOR` de una empresa con invitación `ACEPTADA` puede subir archivos a su expediente. Ningún usuario interno (`ADMIN`, `GESTOR`, `REVISOR`, `AUDITOR`) ni `PLATFORM_ADMIN` puede cargar ni reemplazar documentos en nombre de un oferente.
2. **Inmutabilidad absoluta de versiones:** Cada carga crea una nueva versión (`v1`, `v2`, `v3`...) con su hash **SHA-256** y su propio objeto en Cloudflare R2 (`vault/`). Las versiones anteriores **nunca se sobrescriben ni se eliminan**.
3. **Validación en dos capas:** La plataforma automatiza la **higiene técnica y control de vigencias** al subir, pero la **validez legal y de contenido** la confirma siempre un `REVISOR` humano (o un `ADMIN`/`GESTOR` habilitado).
4. **Aislamiento y cadena de custodia:** Ningún proveedor accede a archivos de otros oferentes, y `PLATFORM_ADMIN` no tiene acceso a bóvedas de clientes. Toda carga, descarga, revisión o cambio de estado deja trazabilidad verificable.

---

## 2. Estructura lógica del documento (3 niveles)

Para evitar sobrescrituras y mantener trazabilidad granular sin complicar el esquema, la gestión documental opera en tres niveles:

1. **Requisito documental (`licitacion_requisitos` — Fase 2):**
   - Definido por `ADMIN` o `GESTOR` mientras la licitación está en `BORRADOR`.
   - Campos clave: `categoria` (`ADMINISTRATIVO`, `TECNICO`, `ECONOMICO`), `nivel_dia_cero` (`1`: Habilitación, `2`: Oferta), `nombre`, `descripcion` (donde se especifican exigencias adicionales como formato o firma externa), `es_obligatorio`, `requiere_vigencia`, `orden` y `revisor_asignado_id` opcional.

2. **Documento de la invitación (`documentos` — Fase 3):**
   - Actúa como el "casillero" único que vincula una invitación (`licitacion_invitaciones`) con un requisito (`licitacion_requisitos`).
   - Mantiene el **estado actual** del requisito (`PENDIENTE`, `CARGADO`, `OBSERVADO`, `APROBADO`, `RECHAZADO`, `VENCIDO`) y apunta a la **versión vigente** más reciente.

3. **Versiones del documento (`documento_versiones` — Fase 3, inmutable):**
   - Cada archivo subido por el `PROVEEDOR` genera una fila nueva numerada secuencialmente (`v1`, `v2`...).
   - Registra: nombre original, peso en bytes, tipo MIME, ruta en almacenamiento (`staging/` -> `vault/`), huella **SHA-256**, `fecha_vigencia` declarada (si `requiere_vigencia = true`), `subido_por_id` y `creado_en`.
   - Cada veredicto de revisión (`OBSERVADO`, `APROBADO`, `RECHAZADO`) queda asociado a una **versión específica**, con autor, fecha y comentario.

---

## 3. Validación en dos capas

### Capa 1: Filtros automáticos de higiene técnica (al subir — Fase 3)

Antes de confirmar la versión en la bóveda, el backend valida el archivo y rechaza la carga de inmediato si incumple alguna regla:

- **Peso permitido:** rechaza archivos vacíos (`0 bytes`), menores a `5 KB` o mayores a `20 MB`.
- **Formato real e integridad:** verifica por contenido real (no solo extensión) que corresponda a un formato permitido (PDF por defecto; opcionalmente PNG/JPG), que no esté corrupto y que **no esté protegido con contraseña**.
- **Estructura mínima (PDF):** verifica que contenga al menos 1 página válida.
- **Bloqueo de duplicados exactos:** impide reutilizar el mismo archivo (mismo SHA-256) en dos requisitos distintos de la misma invitación.
- **Vigencia declarada:** si `requiere_vigencia = true`, el proveedor debe ingresar la fecha de vencimiento al subir; el sistema rechaza la carga si la fecha ya expiró o vence antes de `fecha_cierre_ofertas`.

### Capa 2: Validación humana (evaluación — Fase 3)

El `REVISOR` asignado al requisito (o `ADMIN`/`GESTOR` de la empresa mandante si no tiene revisor específico) verifica manualmente:

- Que el documento corresponda al RUT de la empresa oferente y al requisito solicitado.
- Que la **fecha de vigencia declarada** coincida con la impresa en el archivo (si discrepa, se marca `OBSERVADO` o `RECHAZADO`).
- Que incluya timbres, códigos de verificación o firmas externas cuando el requisito lo exija.

---

## 4. Manejo de firmas y declaraciones

| Escenario                                                                                                            | Tratamiento en TenderSecure                                                                                                                                                                                                                  |
| :------------------------------------------------------------------------------------------------------------------- | :------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| **Documentos con firma externa** _(certificados oficiales, escrituras, boletas de garantía, anexos con FEA/notaría)_ | El proveedor sube el archivo ya firmado externamente. El `REVISOR` valida manualmente su autenticidad; el sistema nunca aprueba automáticamente un documento por contener firma embebida.                                                    |
| **Firma Electrónica Simple (FES) / Declaración trazable nativa** _(aceptación de bases y envío formal de oferta)_    | Se realiza mediante confirmación autenticada dentro de la plataforma al pasar la invitación a `OFERTA_ENVIADA`. Registra usuario, RUT de la empresa, fecha/hora exacta y los hashes SHA-256 de las versiones vigentes incluidas en el envío. |
| **Firma Electrónica Avanzada (FEA) nativa**                                                                          | **Fuera del MVP.** La plataforma no emite ni gestiona certificados FEA propios; si un requisito exige FEA, se trata como documento con firma externa.                                                                                        |

---

## 5. Ciclo de vida y estados de un documento

Flujo principal: `PENDIENTE` -> `CARGADO` -> `APROBADO` (o `OBSERVADO` -> nueva versión -> `CARGADO`, o `RECHAZADO` definitivo). Si un documento `CARGADO` o `APROBADO` expira antes de adjudicar, pasa a `VENCIDO` y admite nueva versión si el plazo lo permite.

| Estado          | Significado                                                                                                                                    | Reglas y transiciones permitidas                                                                                                                                                                             |
| :-------------- | :--------------------------------------------------------------------------------------------------------------------------------------------- | :----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| **`PENDIENTE`** | Requisito sin archivo cargado.                                                                                                                 | El `PROVEEDOR` sube `v1` y pasa a `CARGADO`. Si `es_obligatorio = true`, impide pasar la invitación a `OFERTA_ENVIADA`.                                                                                      |
| **`CARGADO`**   | Archivo recibido que superó los filtros técnicos y de vigencia.                                                                                | Mientras la licitación esté `PUBLICADA` y la invitación siga en `ACEPTADA`, el proveedor puede subir una nueva versión (`v2`). Al pasar a `OFERTA_ENVIADA` o `EN_EVALUACION`, queda congelado para revisión. |
| **`OBSERVADO`** | El `REVISOR` detectó un problema **subsanable** (ej. archivo borroso, página faltante, fecha declarada errónea) y dejó comentario obligatorio. | Bloquea la adjudicación de esa empresa. Habilita al `PROVEEDOR` a subir una nueva versión mientras la licitación esté en `EN_EVALUACION`, volviendo a `CARGADO`.                                             |
| **`APROBADO`**  | Validado por el `REVISOR` asignado (o `ADMIN`/`GESTOR`).                                                                                       | Queda **inmutable** (el proveedor no puede subir nuevas versiones). Solo sale de este estado si expira su vigencia (`VENCIDO`).                                                                              |
| **`RECHAZADO`** | Invalidado de forma **definitiva** por el `REVISOR` con motivo obligatorio (ej. documento adulterado o de otro RUT).                           | **No admite subsanación.** Si el requisito es obligatorio, impide que la empresa pueda ser adjudicada.                                                                                                       |
| **`VENCIDO`**   | El documento `CARGADO` o `APROBADO` superó su `fecha_vigencia` antes de la adjudicación.                                                       | Bloquea la adjudicación hasta que el proveedor cargue y obtenga aprobación de una versión renovada (si la licitación aún está `PUBLICADA` o `EN_EVALUACION`).                                                |

---

## 6. Reglas de almacenamiento, subsanación y compuerta "Día Cero"

1. **Consistencia BD ↔ R2 (Fase 3):** Los archivos se suben primero a `staging/<empresa_id>/...` (con expiración automática tras 1 día), se confirma la transacción en PostgreSQL y luego pasan a `vault/<empresa_id>/...` (protegido con _bucket lock_ WORM). Las descargas usan URLs prefirmadas de corta duración tras validar permisos.
2. **Compuerta "Día Cero" (dos niveles):**
   - **Nivel 1 (Habilitación):** requisitos legales/administrativos obligatorios mínimos.
   - **Nivel 2 (Oferta):** requisitos técnicos/económicos.
   - El sistema bloquea pasar la invitación a `OFERTA_ENVIADA` si falta algún requisito obligatorio, y bloquea adjudicar la licitación (`ADJUDICADA`) a una empresa que no tenga el **100 % de sus requisitos obligatorios en estado `APROBADO` y vigentes**.
3. **Subsanación acotada:** Una vez enviada la oferta o iniciada `EN_EVALUACION`, el proveedor solo puede subir nuevas versiones en requisitos marcados como `OBSERVADO` o `VENCIDO`. El revisor mantiene visible el historial de versiones previas y comentarios anteriores.

---

## 7. Trazabilidad y evolución incremental

### Fase 3 (Módulo `documentos`)

- Tablas `documentos` y `documento_versiones` + integración con Cloudflare R2 (`staging/` -> `vault/`).
- Registro de metadatos de carga, SHA-256, vigencia, envíos con declaración simple y veredictos de revisión por versión.

### Fase 4 (Módulos `auditoria` y `recordatorios`)

- **Bitácora encadenada (`audit_events` — RF02):** registro atómico (en la misma transacción) de cargas, envíos, dictámenes, vencimientos y **cada visualización o descarga** (usuario, rol, cargo informativo, timestamp y hash del documento), con recibos firmados en **Ed25519**.
- **Control automático por reloj (jobs en PostgreSQL / River):** paso automático a `VENCIDO` al cumplirse `fecha_vigencia` y alertas por correo al `PROVEEDOR` y al `GESTOR` ante documentos próximos a vencer o vencidos.
