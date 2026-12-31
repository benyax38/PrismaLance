# Proceso de Invitación y Postulación de Proveedores — TenderSecure

> Documento funcional de reglas de negocio para la convocatoria cerrada de oferentes (`licitacion_invitaciones`), la habilitación de expedientes y las compuertas de control documental ("Día Cero"), alineado con el estado actual del MVP (`Ciclo_de_Vida_Licitacion.md`, `00002_licitaciones_base.sql` y ADR 004).

---

## 1. Propósito y principios del flujo

1. **Segregación de funciones (regla objetivo — pendiente de middleware):** En el modelo de roles del sistema, quien convoca a los oferentes (`GESTOR` o `ADMIN`) está separado de quien evalúa exclusivamente los antecedentes (`REVISOR`). Un `REVISOR` no debe invitar proveedores. _(Nota: en el MVP actual, los endpoints reciben `invitado_por_id` explícito sin middleware de Auth/RBAC)._
2. **Identidad por RUT:** En licitaciones privadas, la identidad real del oferente es el **RUT de la empresa**, no el correo electrónico de un ejecutivo. Esto evita duplicados si cambia el contacto comercial.
3. **Convocatoria cerrada previa a publicar:** Los proveedores se invitan exclusivamente mientras la licitación está en `BORRADOR`. Al pasar a `PUBLICADA`, la lista de invitados queda congelada.
4. **Consentimiento explícito y trazabilidad no destructiva:** Ningún proveedor entra automáticamente a presentar oferta. Una vez `PUBLICADA` la licitación, la empresa invitada debe aceptar (`ACEPTADA`) o rechazar (`RECHAZADA`) formalmente la invitación. Al adjudicar la licitación a un ganador, las demás invitaciones **conservan su estado histórico** (`ACEPTADA`, `RECHAZADA`, `INVITADO`) sin mutaciones masivas.
5. **Protección activa del mandante ("Día Cero"):** El sistema estructura requisitos por nivel (`1` Habilitación / `2` Oferta) desde el MVP y aplicará las validaciones de archivos y vigencia en Fase 3 (`Gestion_Documental.md`) para evitar expedientes incompletos o vencidos.

---

## 2. Requisitos previos para invitar (Fase 2 — MVP)

Para invitar a un proveedor (`InviteProveedor`) se validan las siguientes condiciones en `LicitacionService` y PostgreSQL:

1. **Estado de la licitación:** la licitación existe (UUID válido) y se encuentra en estado **`BORRADOR`**. Una vez `PUBLICADA`, `EN_EVALUACION`, `ADJUDICADA`, `CERRADA` o `CANCELADA`, el sistema rechaza nuevas invitaciones.
2. **Actor convocante:** `invitado_por_id` es un UUID válido registrado en `usuarios` _(la validación de pertenencia a `empresa_mandante_id` con rol `ADMIN` o `GESTOR` queda sujeta al issue de Auth/RBAC)_.
3. **Empresa proveedora válida:** `rut_proveedor` no está vacío, corresponde a una empresa registrada en `empresas` y es distinta de `empresa_mandante_id` (sin auto-invitación en servicio y constraint `empresa_mandante_id <> empresa_proveedora_id`).
4. **Consistencia multi-tenant y sin duplicados:** la pareja `(licitacion_id, empresa_proveedora_id)` es única (`UNIQUE`) y la relación con la licitación respeta `empresa_mandante_id` (`licitacion_inv_mandante_fk`).

> **Nota sobre antecedentes al invitar:** En el flujo privado B2B de TenderSecure, **no se exige que el proveedor tenga documentos cargados antes de ser invitado**. La invitación se envía por RUT de empresa registrada; los requisitos documentales ("Día Cero") se exigen una vez `PUBLICADA` la licitación y aceptada la invitación.

---

## 3. Datos de la invitación y vista del proveedor

### Datos registrados en `licitacion_invitaciones` (Fase 2 — MVP)

- `id`: UUID autogenerado de la invitación.
- `licitacion_id`: UUID de la licitación en `BORRADOR`.
- `empresa_mandante_id`: UUID de la empresa convocante.
- `empresa_proveedora_id`: UUID resuelto a partir de `rut_proveedor`.
- `invitado_por_id`: UUID del usuario que registra la invitación.
- `estado`: nace en **`INVITADO`**.
- `creado_en` / `actualizado_en`: marcas de tiempo de creación y actualización.

### Qué ve el proveedor al publicarse (`PUBLICADA`)

- **Bandeja por proveedor (`GET /api/v1/licitaciones?empresa_proveedora_id=...`):** devuelve las licitaciones en las que la empresa fue invitada. El `monto_estimado` solo se expone si `monto_es_publico = true`. _(Pendiente para Auth/RBAC: enmascarar `empresa_adjudicada_id` para proveedores no ganadores)._
- **Detalle de licitación (`GET /api/v1/licitaciones/:id`):** devuelve cabecera de la licitación, lista completa de requisitos documentales (`licitacion_requisitos`) con categoría, nivel (`1` Habilitación / `2` Oferta), obligatoriedad y vigencia, e invitaciones asociadas. _(Pendiente para Auth/RBAC: filtrar el arreglo `invitaciones` para que cada proveedor vea únicamente su propia invitación y no las de terceros)._

_Restricción:_ Mientras su invitación siga en **`INVITADO`**, el proveedor solo puede responderla (`ACEPTADA` o `RECHAZADA`); no avanza a oferta ni adjudicación.

---

## 4. Ciclo de vida y estados de la invitación (`licitacion_invitaciones`)

Cada invitación soporta los **5 estados** definidos en `00002_licitaciones_base.sql`:

| Estado               | Significado                                                                                    | Reglas y efectos (MVP / Fases siguientes)                                                                                                                     |
| :------------------- | :--------------------------------------------------------------------------------------------- | :------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| **`INVITADO`**       | Empresa agregada por el mandante en `BORRADOR`.                                                | Una vez `PUBLICADA` la licitación, el proveedor puede aceptar o rechazar la invitación (`PATCH /api/v1/licitaciones/:id/invitacion`).                         |
| **`ACEPTADA`**       | El proveedor confirmó su intención de participar.                                              | Habilita su participación en el proceso. En el MVP actual permite ser seleccionado como ganador; si no gana, conserva el estado `ACEPTADA` como trazabilidad. |
| **`RECHAZADA`**      | El proveedor declinó participar.                                                               | Cierra su participación y conserva el estado `RECHAZADA` para auditoría; queda fuera de adjudicación.                                                         |
| **`OFERTA_ENVIADA`** | Estado reservado en el `CHECK` de BD para el envío formal de documentos obligatorios (Fase 3). | Se activará cuando se incorpore la carga y cierre de expediente documental.                                                                                   |
| **`ADJUDICADA`**     | Empresa seleccionada como ganadora única al pasar la licitación a `ADJUDICADA`.                | Asignado atómicamente solo a la invitación de `empresa_adjudicada_id` dentro de la transacción de adjudicación.                                               |

**Regla de respuesta (`RespondInvitacion`):**

- Solo puede ejecutarse cuando la licitación está en **`PUBLICADA`**.
- Solo admite transición desde `INVITADO` hacia **`ACEPTADA`** o **`RECHAZADA`**. Una vez aceptada o rechazada, el proveedor no puede revertir su decisión por sí mismo.

---

## 5. Compuertas de protección "Día Cero" en la entrega (Fase 3 — `Gestion_Documental.md`)

> Las siguientes compuertas corresponden a la siguiente etapa incremental (módulo `documentos`) y **no bloquean** la adjudicación en el MVP de Fase 2:

1. **Compuerta de presentación ("todo o nada") [Fase 3]:**
   - El proveedor podrá subir y versionar archivos de forma gradual mientras la licitación esté `PUBLICADA` y su invitación siga en `ACEPTADA`.
   - La acción **"Enviar oferta"** (`ACEPTADA` -> `OFERTA_ENVIADA`) permanecerá bloqueada hasta completar el **100 % de los requisitos con `es_obligatorio = true`** en estado válido (`CARGADO` o `APROBADO`).
   - Al vencer `fecha_cierre_ofertas`, las invitaciones que sigan en `ACEPTADA` sin envío formal quedarán fuera de plazo.

2. **Bloqueo por documento vencido al momento de subir [Fase 3]:**
   - Para requisitos con `requiere_vigencia = true`, se exigirá declarar fecha de vencimiento al cargar el archivo y se rechazará si está vencido o caduca antes de `fecha_cierre_ofertas`.

3. **Filtros automáticos de higiene documental [Fase 3]:**
   - Validación de tamaño (`>= 5 KB` y `<= 20 MB`), firma real de archivo (PDF/imagen sin cifrado ni corrupción), al menos 1 página válida en PDF y bloqueo de duplicados exactos por SHA-256 dentro de la misma licitación.

4. **Recordatorios y alertas preventivas [Fase 4]:**
   - Notificaciones automáticas escalonadas al proveedor (72 h, 24 h y 6 h antes de `fecha_cierre_ofertas`) y alerta preventiva al `GESTOR` a las 48 h del cierre.

5. **Confirmación de envío y Compuerta de Adjudicación [Fase 3]:**
   - **En Fase 2 (MVP):** la adjudicación valida que `empresa_adjudicada_id` pertenezca a `licitacion_invitaciones` (`licitaciones_ganador_invitado_fk`) y no haya rechazado, actualizando solo su invitación a `ADJUDICADA`.
   - **En Fase 3:** adicionalmente exigirá que la invitación ganadora esté en `OFERTA_ENVIADA` y tenga el **100 % de los requisitos obligatorios en estado `APROBADO` y vigentes**.

---

## 6. Revisión y subsanación (Fase 3)

- Una vez que el proveedor pase a `OFERTA_ENVIADA` (o al avanzar la licitación a `EN_EVALUACION`), los `REVISOR`es asignados evaluarán los documentos cargados por requisito.
- Si un revisor detecta un reparo corregible, marcará el documento como **`OBSERVADO`** con comentario obligatorio para que el proveedor suba una **nueva versión** válida dentro del plazo de subsanación.
- Si un documento obligatorio pasa a **`VENCIDO`** antes de adjudicar, requerirá actualización; si se marca como **`RECHAZADO`**, la decisión será definitiva y bloqueará la adjudicación de ese oferente.
- Las versiones anteriores nunca se sobrescribirán ni se eliminarán.

---

## 7. Eventos obligatorios de auditoría (Fase 4)

Cada una de las siguientes acciones quedará registrada automáticamente en `audit_events` con usuario, rol, empresa, motivo (cuando corresponda) y marca de tiempo:

- Registro de invitación en `BORRADOR` (RUT proveedor, `invitado_por_id`).
- Publicación de la licitación y congelamiento del padrón de invitados (`BORRADOR` -> `PUBLICADA`).
- Respuesta del proveedor (`ACEPTADA` o `RECHAZADA`).
- Carga de cada versión de documento, hash SHA-256 y fecha de vigencia declarada (Fase 3).
- Envío formal de oferta (`ACEPTADA` -> `OFERTA_ENVIADA`) (Fase 3).
- Cambios de estado documental por revisor (`OBSERVADO`, `APROBADO`, `RECHAZADO`) y vencimientos automáticos (`VENCIDO`) (Fase 3).
- Adjudicación (`ADJUDICADA`) o cancelación (`CANCELADA`).
