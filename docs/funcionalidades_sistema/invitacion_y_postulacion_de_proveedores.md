# Proceso de Invitación y Postulación de Proveedores — TenderSecure

> Documento funcional de reglas de negocio para el ciclo de vida de invitación de oferentes, habilitación de expedientes y protección del mandante frente a procesos incompletos ("Día Cero").

---

## 1. Propósito y principios del flujo

1. **Segregación de funciones:** Quien convoca a los oferentes (`GESTOR` asignado o `ADMIN`) está separado de quien evalúa exclusivamente los antecedentes (`REVISOR`). Un `REVISOR` nunca puede invitar ni revocar proveedores.
2. **Identidad por RUT:** En licitaciones privadas, la identidad real del oferente es el **RUT de la empresa**, no el correo electrónico de un ejecutivo. Esto evita duplicados si cambia el contacto comercial.
3. **Consentimiento explícito y trazable:** Ningún proveedor entra automáticamente a una licitación. Incluso si ya tiene cuenta en TenderSecure, debe aceptar o declinar formalmente la invitación para dejar registro auditable.
4. **Protección activa del mandante ("Día Cero"):** El sistema impide que el mandante pierda tiempo revisando expedientes incompletos o adjudique contratos con documentación faltante, vencida o técnicamente inválida.

---

## 2. Requisitos previos para invitar

Un `GESTOR` (en una licitación donde figura como responsable) o un `ADMIN` solo puede enviar invitaciones cuando la licitación cumple todas estas condiciones:

- La licitación se encuentra en estado **`ABIERTA`** (no en `BORRADOR`, `EN_EVALUACION` ni cerrada).
- Cumple todos los requisitos mínimos de publicación (folio único, título/alcance, tipo de licitación, al menos un responsable interno, al menos un requisito obligatorio de "Día Cero" y cronograma válido con fecha de `cierre_recepcion` vigente).

---

## 3. Datos de la invitación y vista previa

### Datos que ingresa el `GESTOR` o `ADMIN`

- **RUT de la empresa proveedora** (obligatorio).
- **Correo electrónico de contacto** (obligatorio).
- **Nombre de referencia** (opcional).
- **Plazo de expiración de la invitación** (`X` días). Regla: la fecha de expiración nunca puede ser posterior a la fecha de `cierre_recepcion` de la licitación.

### Qué ve el proveedor _antes_ de aceptar

Al recibir el correo con el enlace (o al ver la notificación en su panel si ya tiene cuenta), el proveedor accede a una **vista previa resumida** que le permite decidir con criterio si participa:

- Nombre de la empresa mandante que invita.
- Código/folio, nombre, tipo y descripción breve de la licitación.
- Fecha límite para responder la invitación y fecha de `cierre_recepcion`.
- **Lista de nombres de los documentos exigidos** (para evaluar si puede cumplir antes de comprometerse).
- Acciones disponibles: **Aceptar invitación** o **Declinar participación**.

_Restricción:_ Mientras la invitación no sea aceptada, el proveedor **no puede** subir archivos, enviar consultas, ver el detalle interno de etapas ni interactuar con los revisores.

---

## 4. Ciclo de vida y estados de la invitación

Toda invitación atraviesa uno de estos cinco estados:

| Estado          | Significado                                                                                   | Reglas y efectos                                                                                                                                                                                                                 |
| :-------------- | :-------------------------------------------------------------------------------------------- | :------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| **`PENDIENTE`** | Invitación enviada, esperando respuesta del proveedor.                                        | El proveedor ve la vista previa. Puede aceptar o declinar. El `GESTOR` asignado o `ADMIN` puede revocarla.                                                                                                                       |
| **`ACEPTADA`**  | El proveedor confirmó su intención de participar.                                             | Si es nuevo, crea su cuenta (contraseña y razón social/RUT). Si ya existe, confirma con su sesión. Se crea su **Postulación (expediente)** en estado **`EN_CARGA`** y queda registrada la fecha/hora de aceptación en auditoría. |
| **`DECLINADA`** | El proveedor decidió no participar (con motivo opcional).                                     | Se detienen todos los recordatorios automáticos y se notifica al `GESTOR`. No se crea expediente.                                                                                                                                |
| **`EXPIRADA`**  | Vencieron los `X` días configurados o llegó `cierre_recepcion` sin respuesta.                 | El enlace queda inhabilitado y el proveedor ya no puede aceptar, salvo que el `GESTOR` envíe una nueva invitación mientras la licitación siga `ABIERTA`.                                                                         |
| **`REVOCADA`**  | El `GESTOR` asignado o `ADMIN` canceló manualmente la invitación mientras estaba `PENDIENTE`. | Requiere motivo registrado en auditoría. El proveedor pierde acceso a la vista previa.                                                                                                                                           |

**Regla de inmutabilidad tras la aceptación:** Una vez que la invitación pasa a `ACEPTADA`, **ya no puede ser revocada**. Si el mandante decide retirar a un oferente que ya aceptó o subió documentos, debe pasar su postulación a **`DESCALIFICADA`** dejando motivo obligatorio en la bitácora para preservar la trazabilidad completa.

---

## 5. Barreras de protección "Día Cero" (Postulación)

Una vez creada la postulación en estado **`EN_CARGA`**, el sistema aplica cinco barreras progresivas para evitar procesos incompletos:

1. **Envío "todo o nada" (Compuerta de presentación):**
   - El proveedor puede subir archivos de forma gradual y reemplazar versiones mientras su expediente esté en **`EN_CARGA`**.
   - El botón **"Enviar postulación"** permanece **bloqueado** hasta que el 100 % de los requisitos marcados como obligatorios ("Día Cero") tenga un archivo válido cargado.
   - Al enviarla correctamente antes del cierre, la postulación pasa a **`ENVIADA`**.
   - Si llega la fecha exacta de `cierre_recepcion` y el expediente sigue en `EN_CARGA`, el sistema lo marca automáticamente como **`FUERA_DE_PLAZO`**. Ese expediente queda bloqueado y no entra a la bandeja de evaluación de los revisores.

2. **Bloqueo por documento vencido al momento de subir:**
   - Para requisitos que exigen vigencia (ej. certificados tributarios, vigencia de poderes, boletas de garantía), el proveedor debe declarar la fecha de vencimiento al subir el archivo.
   - El sistema **rechaza automáticamente** la carga si el documento ya está vencido o si vence antes de la fecha mínima exigida por el requisito (por defecto, `cierre_recepcion`).

3. **Filtros automáticos de higiene documental (anti-archivos vacíos):** Sin reemplazar la validación legal humana, el sistema rechaza de inmediato archivos técnicamente inválidos antes de guardarlos (detalle completo en `Gestion_Documental.md`):
   - **Peso mínimo y máximo:** rechaza archivos de `0 bytes` o bajo el mínimo (`< 5 KB`), así como archivos sobre el límite máximo (`20 MB`).
   - **Formato e integridad real:** valida que el archivo corresponda realmente a un formato permitido (PDF o imagen válida), que no esté corrupto y que **no esté protegido con contraseña**.
   - **Contenido mínimo de páginas:** en documentos PDF, verifica al menos 1 página válida.
   - **Bloqueo de duplicados exactos:** impide subir exactamente el mismo archivo (misma huella de integridad) en dos o más requisitos distintos dentro de la misma postulación.

4. **Semáforo de riesgo temprano y recordatorios:**
   - **Al proveedor:** recordatorios automáticos escalonados (72 h, 24 h y 6 h antes de `cierre_recepcion`) mientras su expediente siga en `EN_CARGA`.
   - **Al `GESTOR`:** alerta preventiva en su panel si faltan 48 horas para `cierre_recepcion` y un proveedor que aceptó la invitación mantiene un avance bajo (ej. 0 % o menos del 50 % cargado), permitiéndole reaccionar antes de que venza el plazo.

5. **Declaración de responsabilidad (Firma Electrónica Simple) y doble nivel de "Día Cero":**
   - Al hacer clic en **"Enviar postulación"**, el proveedor debe confirmar una declaración explícita de responsabilidad autenticada (Firma Electrónica Simple nativa), confirmando que los documentos corresponden a lo solicitado y están vigentes. Esto queda registrado de forma inmutable en la bitácora vinculado a las huellas de integridad de los archivos enviados.
   - El cumplimiento tiene dos niveles estrictos sin excepciones:
     - **Nivel 1 (`ENVIADA`):** 100 % de requisitos obligatorios cargados y aprobados por los filtros de higiene y vigencia.
     - **Nivel 2 (`HABILITADA`):** 100 % de requisitos obligatorios **`APROBADO`s** por el revisor humano y vigentes. Ningún rol puede adjudicar una licitación a una postulación que tenga documentos obligatorios en estado `PENDIENTE`, `CARGADO`, `OBSERVADO`, `RECHAZADO` o `VENCIDO`.

---

## 6. Revisión temprana y subsanación

- Si la licitación tiene activada la **revisión temprana**, los responsables asignados pueden comenzar a revisar los documentos de las postulaciones que **ya pasaron a estado `ENVIADA`** durante `ABIERTA` (nunca mientras el proveedor sigue editando en `EN_CARGA`).
- Si un revisor detecta un reparo corregible, marca el documento como **`OBSERVADO`** con comentario obligatorio (la postulación pasa a `CON_OBSERVACIONES`). Esto vuelve a bloquear la habilitación hasta que el proveedor suba una **nueva versión** válida dentro del plazo de subsanación.
- Lo mismo aplica si un documento obligatorio pasa automáticamente a **`VENCIDO`** antes de la adjudicación.
- Si un revisor marca un documento obligatorio como **`RECHAZADO`**, la decisión es **definitiva** (no admite nuevas versiones) y deriva en `DESCALIFICADA`.
- Las versiones anteriores nunca se sobrescriben ni se eliminan.

---

## 7. Eventos obligatorios de auditoría

Cada una de las siguientes acciones debe quedar registrada automáticamente en la bitácora de auditoría con usuario, rol, cargo (si aplica), motivo (cuando corresponda) y marca de tiempo:

- Envío de invitación (RUT, correo, fecha de expiración).
- Revocación manual de invitación `PENDIENTE` (con motivo).
- Expiración automática de invitación (`EXPIRADA`).
- Aceptación (`ACEPTADA`) o declinación (`DECLINADA`, con motivo opcional) por parte del proveedor.
- Carga de cada versión de documento y declaración de vigencia.
- Envío formal de postulación (`ENVIADA`) con declaración de responsabilidad y huellas de integridad.
- Cierre automático por reloj como `FUERA_DE_PLAZO`.
