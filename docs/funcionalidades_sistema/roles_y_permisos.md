# Roles, Permisos y Modelo de Acceso — TenderSecure

> Documento fundacional de negocio para el desarrollo de TenderSecure. Define los actores del sistema (plataforma, organizaciones mandantes y proveedores), sus atribuciones exactas a lo largo del ciclo de vida de una licitación privada, las reglas de asignación y aprobación documental, y las historias de usuario base.

---

## 1. Principios de diseño

1. **Separación entre cargo y permiso:** El **cargo** de un trabajador (ej. _"Jefe de Compras"_, _"Abogada"_, _"Ingeniero de Proyectos"_) es un campo informativo de texto libre que se muestra en la interfaz y en la bitácora de auditoría. **Nunca** define permisos. Los permisos se rigen exclusivamente por **roles funcionales fijos**.
2. **Un único rol organizacional por trabajador:** Cada usuario interno posee exactamente **un rol fijo** dentro de su organización (`ADMIN`, `GESTOR`, `REVISOR` o `AUDITOR`). Los roles operativos son acumulativos hacia arriba (`ADMIN` incluye las capacidades de `GESTOR`, y `GESTOR` puede revisar documentos en sus licitaciones), lo que permite operar desde microempresas de 1 persona hasta empresas medianas con segregación estricta, sin necesidad de combinar múltiples roles ni comprometer la independencia del `AUDITOR`.
3. **Aislamiento, privacidad y neutralidad estricta:** Ninguna organización mandante puede ver licitaciones, proveedores ni documentos de otra organización. Ningún proveedor puede ver a otros oferentes ni acceder a licitaciones donde no fue invitado. Asimismo, el operador de plataforma (`PLATFORM_ADMIN`) gestiona altas y estado de organizaciones cliente, pero **no tiene acceso operativo ni de lectura** sobre licitaciones, expedientes ni documentos confidenciales de los clientes.
4. **Segregación de funciones y control de privilegios:** El alta de organizaciones mandantes es exclusiva de `PLATFORM_ADMIN`. La administración de trabajadores y roles dentro de una empresa es exclusiva de su `ADMIN`. Quien gestiona procesos y convoca oferentes (`GESTOR`) solo asigna participación operativa dentro de sus licitaciones (nunca crea cuentas ni otorga roles de empresa), separado de quien evalúa exclusivamente antecedentes (`REVISOR`) y de quien fiscaliza en modo solo lectura (`AUDITOR`).

---

## 2. Modelo de actores y relaciones

El sistema distingue **tres tipos de cuenta**:

### A. Operadores de plataforma (Equipo TenderSecure)

Personal técnico/operativo responsable de administrar la plataforma SaaS a nivel global.

- No pertenecen a ninguna organización mandante ni a ninguna empresa proveedora.
- Su alcance se limita al ciclo de vida comercial y técnico de las organizaciones cliente (alta, plan, suspensión/reactivación y provisión del primer `ADMIN`).

### B. Usuarios internos (trabajadores del mandante)

Personas que pertenecen a la empresa mandante que convoca licitaciones privadas.

- **Organización 1 : N Usuarios:** Cada trabajador interno pertenece a **una única** organización y tiene **un único** rol organizacional.
- **Organización 1 : N Licitaciones:** Cada licitación pertenece a una sola organización.
- **Responsables de licitación (Usuarios N : M Licitaciones):** Un trabajador puede estar asignado como responsable de una o varias licitaciones simultáneamente, y una licitación puede tener uno o varios responsables a cargo.
- **Revisores puntuales por requisito:** Adicionalmente, cualquier trabajador habilitado (`GESTOR` o `REVISOR`) puede ser asignado como revisor específico de uno o más requisitos documentales de una licitación sin convertirse en responsable/editor general del proceso.

### C. Proveedores externos (oferentes)

Empresas invitadas a participar en licitaciones.

- Tienen **cuenta fija propia** (correo y contraseña) asociada a su empresa proveedora (identificada de forma única por su **RUT**).
- Pueden participar en licitaciones de **múltiples organizaciones mandantes** distintas desde un mismo panel.
- Su visibilidad está estrictamente acotada a las invitaciones recibidas y a las postulaciones (expedientes) donde aceptaron participar.

---

## 3. Definición de roles fijos

### Rol de plataforma (Global SaaS)

| Rol                  | Quién lo asigna               | Propósito                   | Alcance operativo                                                                                                                                                                                                                                                                          |
| :------------------- | :---------------------------- | :-------------------------- | :----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| **`PLATFORM_ADMIN`** | Provisión interna del sistema | Operador de plataforma SaaS | Da de alta nuevas organizaciones mandantes y su primer `ADMIN`, suspende o reactiva cuentas por motivos contractuales/seguridad, gestiona planes y consulta métricas técnicas agregadas. **Sin acceso** a licitaciones, ofertas, bóvedas documentales ni edición de bitácoras de clientes. |

### Roles internos (a nivel de Organización mandante)

| Rol           | Quién lo asigna                                | Propósito                        | Alcance operativo                                                                                                                                                                                                                                                                         |
| :------------ | :--------------------------------------------- | :------------------------------- | :---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| **`ADMIN`**   | `PLATFORM_ADMIN` (alta inicial) u otro `ADMIN` | Administrador de la organización | Control total sobre su empresa: gestiona trabajadores, asigna roles internos, configura la cuenta y tiene acceso completo a todas las licitaciones, invitaciones, revisiones, adjudicaciones y bitácora de auditoría de su organización. En PyMEs puede operar todo el ciclo por sí solo. |
| **`GESTOR`**  | Solo `ADMIN`                                   | Gestor de licitaciones           | Crea licitaciones y gestiona integralmente aquellas donde figura como responsable: define etapas, plazos y requisitos, asigna responsables y revisores operativos, invita o revoca proveedores, responde consultas, revisa documentos y ejecuta el cierre del proceso.                    |
| **`REVISOR`** | Solo `ADMIN`                                   | Evaluador / Validador            | Revisa, observa, aprueba o rechaza documentos en las licitaciones donde fue asignado como responsable o en los requisitos específicos donde fue designado revisor (ej. área técnica o jurídica). No crea ni edita licitaciones, no invita proveedores ni gestiona usuarios.               |
| **`AUDITOR`** | Solo `ADMIN`                                   | Consulta y fiscalización         | Acceso de **solo lectura** a todas las licitaciones, expedientes, documentos y bitácora de auditoría de su organización (pensado para Gerencia, Directorio o auditoría interna). Nunca puede alterar estados ni acumular permisos de escritura.                                           |

### Rol externo

| Rol             | Quién lo asigna                   | Propósito         | Alcance operativo                                                                                                                                                                                                                |
| :-------------- | :-------------------------------- | :---------------- | :------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| **`PROVEEDOR`** | Externo (vía invitación aceptada) | Oferente invitado | Revisa vistas previas de invitaciones para aceptar o declinar, envía consultas (si la etapa está activa), carga versiones de documentos, envía su postulación formal y subsana documentos observados o vencidos dentro de plazo. |

---

## 4. Matriz detallada de permisos

Leyenda: **Sí** (permitido) | **Solo asignadas** (solo en licitaciones donde figura como responsable) | **Asignadas / Requisito** (en licitaciones donde es responsable o donde tiene al menos un requisito asignado como revisor puntual) | **Solo propias** (solo en sus propias invitaciones o postulaciones) | **No** (denegado).

| Módulo / Acción                                                     | `PLATFORM_ADMIN` | `ADMIN` |          `GESTOR`           |          `REVISOR`          | `AUDITOR` | `PROVEEDOR`  |
| :------------------------------------------------------------------ | :--------------: | :-----: | :-------------------------: | :-------------------------: | :-------: | :----------: |
| **Plataforma SaaS (Global)**                                        |                  |         |                             |                             |           |              |
| Crear, suspender o reactivar organizaciones mandantes               |        Sí        |   No    |             No              |             No              |    No     |      No      |
| Provisionar el primer `ADMIN` de una organización                   |        Sí        |   No    |             No              |             No              |    No     |      No      |
| Gestionar planes/límites y ver métricas técnicas agregadas          |        Sí        |   No    |             No              |             No              |    No     |      No      |
| **Organización y Usuarios (por Tenant)**                            |                  |         |                             |                             |           |              |
| Ver configuración y plan de la organización                         |        No        |   Sí    |             No              |             No              |    Sí     |      No      |
| Invitar, editar o desactivar trabajadores                           |        No        |   Sí    |             No              |             No              |    No     |      No      |
| Asignar o cambiar el rol organizacional de un trabajador            |        No        |   Sí    |             No              |             No              |    No     |      No      |
| **Licitaciones y Configuración**                                    |                  |         |                             |                             |           |              |
| Crear licitación en estado `BORRADOR`                               |        No        |   Sí    |            Sí\*             |             No              |    No     |      No      |
| Definir requisitos documentales ("Día Cero") y etapas               |        No        |   Sí    |      Solo asignadas\*       |             No              |    No     |      No      |
| Asignar responsables y revisores operativos a una licitación        |        No        |   Sí    |      Solo asignadas\*       |             No              |    No     |      No      |
| Publicar licitación (`BORRADOR` -> `ABIERTA`)                       |        No        |   Sí    |      Solo asignadas\*       |             No              |    No     |      No      |
| Editar licitación, prorrogar plazos o cancelar proceso              |        No        |   Sí    |      Solo asignadas\*       |             No              |    No     |      No      |
| Adjudicar (ganador único) o declarar `DESIERTA`                     |        No        |   Sí    |      Solo asignadas\*       |             No              |    No     |      No      |
| Ver listado y dashboard de licitaciones                             |        No        |   Sí    |             Sí              |    Asignadas / Requisito    |    Sí     | Solo propias |
| **Consultas y Aclaraciones (si etapa activa)**                      |                  |         |                             |                             |           |              |
| Enviar consultas sobre bases o requisitos                           |        No        |   No    |             No              |             No              |    No     | Solo propias |
| Responder y publicar aclaraciones a participantes                   |        No        |   Sí    |      Solo asignadas\*       |             No              |    No     |      No      |
| Ver consultas y aclaraciones publicadas                             |        No        |   Sí    |             Sí              |    Asignadas / Requisito    |    Sí     | Solo propias |
| **Invitaciones y Postulaciones**                                    |                  |         |                             |                             |           |              |
| Invitar proveedores (RUT + correo) o revocar invitación `PENDIENTE` |        No        |   Sí    |      Solo asignadas\*       |             No              |    No     |      No      |
| Aceptar o declinar una invitación                                   |        No        |   No    |             No              |             No              |    No     | Solo propias |
| Enviar postulación formal (con declaración de responsabilidad)      |        No        |   No    |             No              |             No              |    No     | Solo propias |
| Descalificar o retirar una postulación con motivo auditado          |        No        |   Sí    |      Solo asignadas\*       |             No              |    No     |      No      |
| Ver lista de oferentes de una licitación                            |        No        |   Sí    |             Sí              |    Asignadas / Requisito    |    Sí     |      No      |
| Ver estado de cumplimiento ("Día Cero")                             |        No        |   Sí    |             Sí              |    Asignadas / Requisito    |    Sí     | Solo propias |
| **Bóveda Documental**                                               |                  |         |                             |                             |           |              |
| Subir documentos / nuevas versiones                                 |        No        | No\*\*  |           No\*\*            |           No\*\*            |    No     | Solo propias |
| Descargar y visualizar documentos                                   |        No        |   Sí    |             Sí              |    Asignadas / Requisito    |    Sí     | Solo propias |
| Eliminar versiones de documentos                                    |        No        |   No    |             No              |             No              |    No     |      No      |
| **Revisión y Aprobación**                                           |                  |         |                             |                             |           |              |
| Aprobar / observar / rechazar documentos                            |        No        |   Sí    | Asignadas / Requisito\*\*\* | Asignadas / Requisito\*\*\* |    No     |      No      |
| Ver historial de revisiones y comentarios                           |        No        |   Sí    |             Sí              |    Asignadas / Requisito    |    Sí     | Solo propias |
| **Auditoría y Alertas**                                             |                  |         |                             |                             |           |              |
| Ver bitácora de auditoría de la organización                        |        No        |   Sí    |       Solo asignadas        |    Asignadas / Requisito    |    Sí     |      No      |
| Recibir alertas de plazos, riesgo temprano y vencimientos           |        No        |   Sí    |       Solo asignadas        |    Asignadas / Requisito    |    No     | Solo propias |

_\*Nota: El `GESTOR` que crea una licitación queda automáticamente asignado como responsable de ese proceso._
_\*\*Nota: Los documentos del oferente solo los sube el `PROVEEDOR` para preservar la integridad de origen en la auditoría._
_\*\*\*Nota: Un trabajador asignado únicamente como `revisor_asignado` de un requisito (sin ser responsable general de la licitación) solo puede emitir veredicto sobre ese requisito específico, y no puede editar ni cerrar la licitación._

---

## 5. Reglas de negocio de asignación, aprobación y "Día Cero"

1. **Neutralidad de la plataforma:** `PLATFORM_ADMIN` nunca puede leer documentos confidenciales de un cliente, intervenir en una licitación, saltarse la compuerta "Día Cero" ni alterar bitácoras de auditoría. Sus propias acciones administrativas (alta, suspensión o reactivación de organizaciones y provisión del primer `ADMIN`) quedan registradas en auditoría con motivo y marca de tiempo.
2. **Continuidad administrativa (múltiples `ADMIN`):**
   - Una organización puede contar con **uno o más usuarios con rol `ADMIN`** para evitar bloqueos operativos ante ausencias o rotación.
   - El sistema **impide desactivar o cambiar de rol al último `ADMIN` activo** de la organización.
3. **Responsables de licitación vs. revisor puntual de requisito:**
   - Toda licitación debe tener al menos un trabajador asignado como responsable antes de poder publicarse (`ABIERTA`). Un mismo trabajador puede estar a cargo de múltiples licitaciones de su organización.
   - Asignar a un trabajador (`GESTOR` o `REVISOR`) como **revisor específico de un requisito** le otorga acceso de lectura a esa licitación y permiso para evaluar **exclusivamente** ese requisito, sin convertirlo en responsable general ni habilitarle permisos de edición, invitación o cierre.
4. **Aprobación dirigida por requisito:**
   - Cada requisito documental de una licitación puede tener un **revisor asignado** opcional.
   - **Si tiene un revisor asignado:** únicamente ese trabajador (o un `ADMIN`) puede aprobar, observar o rechazar los documentos asociados a ese requisito (ej. área jurídica revisa vigencia de poderes; área técnica revisa fichas técnicas).
   - **Si no tiene revisor asignado:** cualquiera de los trabajadores responsables de la licitación (con rol `ADMIN`, `GESTOR` o `REVISOR`) puede revisarlo; la primera decisión válida actualiza el estado del documento.
5. **Inmutabilidad de versiones y reglas de revisión:**
   - Si un documento es marcado como **`OBSERVADO`** (o pasa automáticamente a **`VENCIDO`**), el `PROVEEDOR` puede subir una **nueva versión** dentro del plazo permitido. Las versiones anteriores nunca se sobrescriben ni se eliminan.
   - Si un documento es marcado como **`RECHAZADO`**, la decisión es **definitiva** y no permite subir nuevas versiones; si el requisito es obligatorio, impide habilitar la postulación y deriva en `DESCALIFICADA`.
   - Para marcar un documento como `OBSERVADO` o `RECHAZADO` el comentario es obligatorio; para `APROBADO` es opcional. Cada veredicto queda registrado sobre la versión evaluada (quién revisó, su rol, su cargo informativo, veredicto, comentario y fecha/hora) y genera un registro permanente en la bitácora de auditoría.
6. **Compuerta "Día Cero" en dos niveles (bloqueo absoluto):**
   - **Nivel 1 (`ENVIADA`):** una postulación en `EN_CARGA` solo puede enviarse cuando el 100 % de los requisitos obligatorios de "Día Cero" tiene un archivo cargado que superó los filtros de higiene técnica y vigencia.
   - **Nivel 2 (`HABILITADA`):** una postulación solo pasa a `HABILITADA` cuando el 100 % de sus requisitos obligatorios se encuentra en estado **`APROBADO`** y vigente.
   - **Sin excepciones:** ningún rol (ni `ADMIN` ni `PLATFORM_ADMIN`) puede adjudicar una licitación a una postulación que no se encuentre en estado `HABILITADA`.
7. **Transparencia en operación reducida (PyMEs):**
   - En empresas pequeñas donde no existe equipo separado, el sistema permite que una misma persona (`ADMIN` o `GESTOR` responsable) cree la licitación, revise los documentos y ejecute la adjudicación.
   - Esta operación queda completamente transparente en la bitácora de auditoría (registrando usuario, rol y cargo en cada hito), sin requerir múltiples cuentas ficticias.

---

## 6. Historias de usuario base

### `PLATFORM_ADMIN`

- **HU-00 (Alta y gobierno de organizaciones):** Como `PLATFORM_ADMIN`, quiero registrar una nueva organización mandante (con su RUT y razón social), provisionar su primer `ADMIN` y suspender o reactivar su cuenta si corresponde, sin acceder a sus licitaciones ni documentos, para operar el SaaS garantizando confidencialidad y neutralidad.
  - _Criterio de aceptación:_ Al crear una organización se habilita su primer `ADMIN`; si una organización es suspendida, sus trabajadores no pueden operar licitaciones activas; las rutas de licitaciones, postulaciones y bóveda documental siempre deniegan acceso a `PLATFORM_ADMIN`.

### `ADMIN`

- **HU-01 (Gestión de equipo y continuidad):** Como `ADMIN`, quiero invitar trabajadores de mi empresa, indicar su cargo informativo y asignarles un rol único (`ADMIN`, `GESTOR`, `REVISOR` o `AUDITOR`), para controlar quién puede administrar la cuenta, gestionar licitaciones, revisar o auditar.
  - _Criterio de aceptación:_ El trabajador recibe acceso a la organización con los permisos exactos de su rol; si se desactiva su cuenta, pierde el acceso de inmediato. El sistema impide desactivar o degradar al último `ADMIN` activo de la organización.

### `GESTOR`

- **HU-02 (Configuración y publicación):** Como `GESTOR`, quiero crear una licitación con código/folio, alcance, tipo/rubro, cronograma, requisitos obligatorios de "Día Cero" y responsables internos (asignando opcionalmente un revisor específico por requisito), para asegurar que cada área valide lo que le corresponde.
  - _Criterio de aceptación:_ No se puede pasar de `BORRADOR` a `ABIERTA` sin folio único, título/alcance, tipo de licitación, al menos un responsable, al menos un requisito obligatorio de "Día Cero" y fechas cronológicamente coherentes. Asignar un revisor puntual a un requisito no le otorga permisos para editar la licitación.
- **HU-03 (Invitación de oferentes):** Como `GESTOR`, quiero invitar proveedores indicando su RUT, correo y plazo de expiración en una licitación `ABIERTA`, para que acepten formalmente y carguen sus antecedentes en un expediente centralizado.
  - _Criterio de aceptación:_ Se crea una invitación en estado `PENDIENTE` con vista previa de requisitos; recién cuando el proveedor hace clic en aceptar se genera su postulación en estado `EN_CARGA`.

### `PROVEEDOR`

- **HU-04 (Carga, envío y subsanación documental):** Como `PROVEEDOR`, quiero ver en un solo panel mis invitaciones y licitaciones activas, subir los documentos requeridos con su fecha de vigencia, enviar mi postulación completa y subir nuevas versiones si algún archivo es `OBSERVADO` o pasa a `VENCIDO`, para cumplir con el "Día Cero" antes del cierre.
  - _Criterio de aceptación:_ El sistema muestra el porcentaje de cumplimiento, bloquea el envío mientras falte algún documento obligatorio o válido, exige declaración de responsabilidad al enviar y conserva el historial de versiones previas al resubir un archivo.

### `REVISOR`

- **HU-05 (Revisión y trazabilidad):** Como `REVISOR`, quiero acceder a los expedientes de las licitaciones o requisitos donde fui asignado, visualizar o descargar los documentos y aprobarlos, o bien observarlos o rechazarlos con comentario obligatorio, para dejar respaldo auditable de mi validación humana.
  - _Criterio de aceptación:_ Solo puedo revisar documentos donde soy el revisor asignado (o requisitos sin revisor específico dentro de las licitaciones donde figuro como responsable); cada veredicto queda registrado sobre la versión evaluada y en la bitácora de auditoría con mi usuario, rol, cargo y marca de tiempo.

### `AUDITOR`

- **HU-06 (Fiscalización sin riesgo de alteración):** Como `AUDITOR`, quiero consultar cualquier licitación de mi organización, ver qué documentos se aprobaron y revisar la bitácora completa de acciones, sin poder modificar ningún estado, para respaldar decisiones ante el directorio.
  - _Criterio de aceptación:_ Todas las vistas se presentan en modo solo lectura y el sistema impide cualquier acción de creación, edición, invitación, carga o aprobación.
