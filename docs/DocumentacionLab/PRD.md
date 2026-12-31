# PRD — Product Requirements Document

> Plantilla reutilizable para describir qué producto se está construyendo, para quién, por qué existe, qué alcance tiene y cómo se valida que cumple su objetivo.

## 1. Identificación del producto

| Campo | Descripción |
| --- | --- |
| Nombre del producto | `TenderSecure` |
| Versión del documento | `v0.1` |
| Fecha | `[03-10-26]` |
| Responsable de producto | `[Nombre / rol]` |
| Responsable técnico | `[Nombre / rol]` |
| Estado | `Borrador / En revisión / Aprobado / Obsoleto` |

## 2. Resumen ejecutivo

Describe el producto en 3 a 5 líneas.

```text
(BORRADOR)
TenderSecure es una plataforma SaaS B2B dirigida a empresas mandantes que centraliza y estandariza la exigencia, revisión y validación de la documentación recurrente de sus proveedores en licitaciones privadas (balances, F-29, boletas de garantía, poderes notariales, certificados laborales y previsionales, entre otros). Implementa una bóveda documental con plantillas de requisitos reutilizables por tipo de licitación, una barrera de "Día Cero" que impide que un proveedor avance mientras no tenga el 100 % de sus documentos aprobados y vigentes, un motor de alertas sobre vencimientos y plazos críticos, y un log de auditoría inmutable que sirve como evidencia frente a fiscalizadores y al directorio.
```

## 3. Contexto y problema

### Problema actual

- `Descubrir tarde (por ejemplo, después de años) que el representante legal o la estructura de un proveedor clave cambió sin previo aviso, exponiendo a la empresa a un riesgo legal no detectado [E-01].`

- `Vulnerabilidad de la información: cualquier persona interna puede alterar un documento o correo y hacerlo pasar como válido frente a una auditoría, sin un registro confiable de quién lo hizo [E-02].`

- `Costos legales y operativos (multas) por dejar avanzar o adjudicar a un proveedor que en realidad no cumplía con los requisitos legales, financieros o técnicos exigidos [E-04].`

- `Un profesional de licitaciones pierde tiempo "persiguiendo" por correo a otras áreas internas y a los proveedores para que cumplan los plazos y entreguen la documentación exigida [E-04].`

- `Dispersión crítica de fuentes documentales: el expediente de un proveedor depende de carpetas compartidas (Drive) y archivos dispersos, donde se pierde el historial de modificaciones [E-01, E-04].`

- `El control se lleva en planillas descentralizadas que no se actualizan en tiempo real.`

- `Fechas críticas (como foros de preguntas, entrega de garantías, cierres o vencimientos de certificados de proveedores) se pasan por alto debido a la falta de alertas centralizadas [E-03, E-04].`

- `No hay claridad sobre quién modificó un documento de un proveedor, o cuál versión es la vigente, al rotar el personal comercial o legal que lo gestionaba.`

- `Se debe ingresar manualmente a portales externos (por ejemplo, Mercado Público) solo para verificar los plazos de la propia licitación [E-04].`

### Evidencia o señales

Entrevistas con el actor que decide (Gerente de Área / Telecomunicaciones-Datacenters, [E-01]) y con las responsables técnicas de licitaciones (Servicios [E-03], Hospital/CRS [E-04]) que reportan: pérdida de tiempo recopilando y persiguiendo certificados internos y externos, dependencia de Google Drive sin historial confiable, y riesgo de adjudicar a proveedores que luego resultan no cumplir sus requisitos legales o financieros. Ver `DocumentacionTeoria/propuesta-valor.md`.

### Consecuencia de no resolverlo

Adjudicar o dejar avanzar a un proveedor con certificados vencidos, poderes notariales no vigentes o un representante legal desactualizado, exponiendo a la empresa a multas, costos legales y a no contar con evidencia auditable que presentar ante fiscalizadores o directorio.

## 4. Objetivos

### Objetivo principal

- `Que el mandante centralice la exigencia, revisión y aprobación de la documentación de sus proveedores en cada licitación, sin dejar avanzar a ningún proveedor con documentos faltantes o vencidos ("Día Cero"), y con un registro de auditoría inalterable de quién pidió, subió, revisó y aprobó cada archivo.`

### Objetivos secundarios (BORRADOR)

- `[Mostrar plazos de solicitudes]`
- `[Cotizar entre distintos proveedores]`
- `[Mostrar los flujos de acciones]`
- `[Generador de reportes]`
- `[Posibilidad imprimir documentos]`

### No objetivos

Todo lo que explícitamente queda fuera para evitar scope creep.

- `[Scraping automatizado no autorizado de portales gubernamentales o Dicom (la carga e integración se apoya en carga manual asistida y APIs oficiales autorizadas).]`
- `Firma Electrónica Avanzada (FEA) nativa: una plantilla puede exigir que el proveedor entregue un documento ya firmado ("firma requerida"), pero TenderSecure no firma documentos ni emite certificados. La única firma dentro de la plataforma es la Firma Electrónica Simple (FES) de la aceptación de bases y la declaración de responsabilidad (ver RN-5).`
- `Validación automática de autenticidad: la revisión de documentos falsificados la hace siempre una persona [E-04].`
- `Gestión financiera o transaccional de la licitación (ofertas económicas, pagos).`

## 5. Usuarios objetivo

| Usuario / actor | Necesidad | Nivel de acceso | Frecuencia de uso |
| --- | --- | --- | --- |
| `Operador de plataforma (equipo TenderSecure)` | `Dar de alta, suspender y reactivar organizaciones mandantes, sin acceso a sus licitaciones ni documentos` | `PLATFORM_ADMIN` | `[Por definir]` |
| `Administrador del mandante` | `Gestionar trabajadores y roles, con acceso completo a las licitaciones de su organización [E-03, E-04]` | `ADMIN` | `Diaria` |
| `Gestor de licitaciones` | `Crear licitaciones, invitar proveedores, revisar documentos y cerrar los procesos a su cargo [E-03, E-04]` | `GESTOR` | `Diaria` |
| `Revisor (ej. área jurídica o técnica)` | `Aprobar, observar o rechazar los documentos que le asignaron` | `REVISOR` | `Por licitación` |
| `Auditor (gerencia, directorio o auditoría interna)` | `Consultar expedientes y el registro de auditoría como evidencia ante directorio o fiscalizadores [E-01, E-02]` | `AUDITOR` (solo lectura) | `Semanal` |
| `Proveedor / oferente` | `Ver los requisitos y plazos y subir sus documentos en el portal de proveedores [E-03]` | `PROVEEDOR` (solo sus invitaciones y postulaciones) | `Por licitación` |

### Principios de acceso

1. **Separación entre cargo y permiso:** El **cargo** de un trabajador (ej. _"Jefe de Compras"_, _"Abogada"_, _"Ingeniero de Proyectos"_) es un campo informativo de texto libre que se muestra en la interfaz y en la bitácora de auditoría. **Nunca** define permisos. Los permisos se rigen exclusivamente por **roles funcionales fijos**.
2. **Un único rol organizacional por trabajador:** Cada usuario interno posee exactamente **un rol fijo** dentro de su organización (`ADMIN`, `GESTOR`, `REVISOR` o `AUDITOR`). Los roles operativos son acumulativos hacia arriba (`ADMIN` incluye las capacidades de `GESTOR`, y `GESTOR` puede revisar documentos en sus licitaciones), lo que permite operar desde microempresas de 1 persona hasta empresas medianas con segregación estricta, sin necesidad de combinar múltiples roles ni comprometer la independencia del `AUDITOR`.
3. **Aislamiento, privacidad y neutralidad estricta:** Ninguna organización mandante puede ver licitaciones, proveedores ni documentos de otra organización. Ningún proveedor puede ver a otros oferentes ni acceder a licitaciones donde no fue invitado. Asimismo, el operador de plataforma (`PLATFORM_ADMIN`) gestiona altas y estado de organizaciones cliente, pero **no tiene acceso operativo ni de lectura** sobre licitaciones, expedientes ni documentos confidenciales de los clientes.
4. **Segregación de funciones y control de privilegios:** El alta de organizaciones mandantes es exclusiva de `PLATFORM_ADMIN`. La administración de trabajadores y roles dentro de una empresa es exclusiva de su `ADMIN`. Quien gestiona procesos y convoca oferentes (`GESTOR`) solo asigna participación operativa dentro de sus licitaciones (nunca crea cuentas ni otorga roles de empresa), separado de quien evalúa exclusivamente antecedentes (`REVISOR`) y de quien fiscaliza en modo solo lectura (`AUDITOR`).

### Tipos de cuenta y relaciones

El sistema distingue **tres tipos de cuenta**:

#### A. Operadores de plataforma (Equipo TenderSecure)

Personal técnico/operativo responsable de administrar la plataforma SaaS a nivel global.

- No pertenecen a ninguna organización mandante ni a ninguna empresa proveedora.
- Su alcance se limita al ciclo de vida comercial y técnico de las organizaciones cliente (alta, plan, suspensión/reactivación y provisión del primer `ADMIN`).

#### B. Usuarios internos (trabajadores del mandante)

Personas que pertenecen a la empresa mandante que convoca licitaciones privadas.

- **Organización 1 : N Usuarios:** Cada trabajador interno pertenece a **una única** organización y tiene **un único** rol organizacional.
- **Organización 1 : N Licitaciones:** Cada licitación pertenece a una sola organización.
- **Responsables de licitación (Usuarios N : M Licitaciones):** Un trabajador puede estar asignado como responsable de una o varias licitaciones simultáneamente, y una licitación puede tener uno o varios responsables a cargo.
- **Revisores puntuales por requisito:** Adicionalmente, cualquier trabajador habilitado (`GESTOR` o `REVISOR`) puede ser asignado como revisor específico de uno o más requisitos documentales de una licitación sin convertirse en responsable/editor general del proceso.

#### C. Proveedores externos (oferentes)

Empresas invitadas a participar en licitaciones.

- Tienen **cuenta fija propia** (correo y contraseña) asociada a su empresa proveedora (identificada de forma única por su **RUT**).
- Pueden participar en licitaciones de **múltiples organizaciones mandantes** distintas desde un mismo panel.
- Su visibilidad está estrictamente acotada a las invitaciones recibidas y a las postulaciones (expedientes) donde aceptaron participar.

### Definición de roles

#### Rol de plataforma (Global SaaS)

| Rol | Quién lo asigna | Propósito | Alcance operativo |
| --- | --- | --- | --- |
| **`PLATFORM_ADMIN`** | Provisión interna del sistema | Operador de plataforma SaaS | Da de alta nuevas organizaciones mandantes y su primer `ADMIN`, suspende o reactiva cuentas por motivos contractuales/seguridad, gestiona planes y consulta métricas técnicas agregadas. **Sin acceso** a licitaciones, ofertas, bóvedas documentales ni edición de bitácoras de clientes. |

#### Roles internos (a nivel de Organización mandante)

| Rol | Quién lo asigna | Propósito | Alcance operativo |
| --- | --- | --- | --- |
| **`ADMIN`** | `PLATFORM_ADMIN` (alta inicial) u otro `ADMIN` | Administrador de la organización | Control total sobre su empresa: gestiona trabajadores, asigna roles internos, configura la cuenta y tiene acceso completo a todas las licitaciones, invitaciones, revisiones, adjudicaciones y bitácora de auditoría de su organización. En PyMEs puede operar todo el ciclo por sí solo. |
| **`GESTOR`** | Solo `ADMIN` | Gestor de licitaciones | Crea licitaciones y gestiona integralmente aquellas donde figura como responsable: define etapas, plazos y requisitos, asigna responsables y revisores operativos, invita o revoca proveedores, responde consultas, revisa documentos y ejecuta el cierre del proceso. |
| **`REVISOR`** | Solo `ADMIN` | Evaluador / Validador | Revisa, observa, aprueba o rechaza documentos en las licitaciones donde fue asignado como responsable o en los requisitos específicos donde fue designado revisor (ej. área técnica o jurídica). No crea ni edita licitaciones, no invita proveedores ni gestiona usuarios. |
| **`AUDITOR`** | Solo `ADMIN` | Consulta y fiscalización | Acceso de **solo lectura** a todas las licitaciones, expedientes, documentos y bitácora de auditoría de su organización (pensado para Gerencia, Directorio o auditoría interna). Nunca puede alterar estados ni acumular permisos de escritura. |

#### Rol externo

| Rol | Quién lo asigna | Propósito | Alcance operativo |
| --- | --- | --- | --- |
| **`PROVEEDOR`** | Externo (vía invitación aceptada) | Oferente invitado | Revisa vistas previas de invitaciones para aceptar o declinar, envía consultas (si la etapa está activa), carga versiones de documentos, envía su postulación formal y subsana documentos observados o vencidos dentro de plazo. |

### Matriz de permisos

Leyenda: **Sí** (permitido) | **Solo asignadas** (solo en licitaciones donde figura como responsable) | **Asignadas / Requisito** (en licitaciones donde es responsable o donde tiene al menos un requisito asignado como revisor puntual) | **Solo propias** (solo en sus propias invitaciones o postulaciones) | **No** (denegado).

| Módulo / Acción | `PLATFORM_ADMIN` | `ADMIN` | `GESTOR` | `REVISOR` | `AUDITOR` | `PROVEEDOR` |
| --- | --- | --- | --- | --- | --- | --- |
| **Plataforma SaaS (Global)** |  |  |  |  |  |  |
| Crear, suspender o reactivar organizaciones mandantes | Sí | No | No | No | No | No |
| Provisionar el primer `ADMIN` de una organización | Sí | No | No | No | No | No |
| Gestionar planes/límites y ver métricas técnicas agregadas | Sí | No | No | No | No | No |
| **Organización y Usuarios (por Tenant)** |  |  |  |  |  |  |
| Ver configuración y plan de la organización | No | Sí | No | No | Sí | No |
| Invitar, editar o desactivar trabajadores | No | Sí | No | No | No | No |
| Asignar o cambiar el rol organizacional de un trabajador | No | Sí | No | No | No | No |
| **Licitaciones y Configuración** |  |  |  |  |  |  |
| Crear licitación en estado `BORRADOR` | No | Sí | Sí\* | No | No | No |
| Definir requisitos documentales ("Día Cero") y etapas | No | Sí | Solo asignadas\* | No | No | No |
| Asignar responsables y revisores operativos a una licitación | No | Sí | Solo asignadas\* | No | No | No |
| Publicar licitación (`BORRADOR` -> `ABIERTA`) | No | Sí | Solo asignadas\* | No | No | No |
| Editar licitación, prorrogar plazos o cancelar proceso | No | Sí | Solo asignadas\* | No | No | No |
| Adjudicar (ganador único) o declarar `DESIERTA` | No | Sí | Solo asignadas\* | No | No | No |
| Ver listado y dashboard de licitaciones | No | Sí | Sí | Asignadas / Requisito | Sí | Solo propias |
| **Consultas y Aclaraciones (si etapa activa)** |  |  |  |  |  |  |
| Enviar consultas sobre bases o requisitos | No | No | No | No | No | Solo propias |
| Responder y publicar aclaraciones a participantes | No | Sí | Solo asignadas\* | No | No | No |
| Ver consultas y aclaraciones publicadas | No | Sí | Sí | Asignadas / Requisito | Sí | Solo propias |
| **Invitaciones y Postulaciones** |  |  |  |  |  |  |
| Invitar proveedores (RUT + correo) o revocar invitación `PENDIENTE` | No | Sí | Solo asignadas\* | No | No | No |
| Aceptar o declinar una invitación | No | No | No | No | No | Solo propias |
| Enviar postulación formal (con declaración de responsabilidad) | No | No | No | No | No | Solo propias |
| Descalificar o retirar una postulación con motivo auditado | No | Sí | Solo asignadas\* | No | No | No |
| Ver lista de oferentes de una licitación | No | Sí | Sí | Asignadas / Requisito | Sí | No |
| Ver estado de cumplimiento ("Día Cero") | No | Sí | Sí | Asignadas / Requisito | Sí | Solo propias |
| **Bóveda Documental** |  |  |  |  |  |  |
| Subir documentos / nuevas versiones | No | No\*\* | No\*\* | No\*\* | No | Solo propias |
| Descargar y visualizar documentos | No | Sí | Sí | Asignadas / Requisito | Sí | Solo propias |
| Eliminar versiones de documentos | No | No | No | No | No | No |
| **Revisión y Aprobación** |  |  |  |  |  |  |
| Aprobar / observar / rechazar documentos | No | Sí | Asignadas / Requisito\*\*\* | Asignadas / Requisito\*\*\* | No | No |
| Ver historial de revisiones y comentarios | No | Sí | Sí | Asignadas / Requisito | Sí | Solo propias |
| **Auditoría y Alertas** |  |  |  |  |  |  |
| Ver bitácora de auditoría de la organización | No | Sí | Solo asignadas | Asignadas / Requisito | Sí | No |
| Recibir alertas de plazos, riesgo temprano y vencimientos | No | Sí | Solo asignadas | Asignadas / Requisito | No | Solo propias |

_\*Nota: El `GESTOR` que crea una licitación queda automáticamente asignado como responsable de ese proceso._
_\*\*Nota: Los documentos del oferente solo los sube el `PROVEEDOR` para preservar la integridad de origen en la auditoría._
_\*\*\*Nota: Un trabajador asignado únicamente como `revisor_asignado` de un requisito (sin ser responsable general de la licitación) solo puede emitir veredicto sobre ese requisito específico, y no puede editar ni cerrar la licitación._

## 6. Ficha técnica del producto

(BORRADOR)
| Categoría | Definición |
| --- | --- |
| Tipo de producto | `--> SAS [SaaS / backoffice / marketplace / sistema interno / app móvil / landing / API / etc.]` |
| Dominio | `--> Procurement & Compliance [Eventos, educación, salud, finanzas, logística, etc.]` |
| Plataforma | ` --> (Web / Desktop) [HTTP/REST / móvil / escritorio / API / híbrido]` |
| Dispositivos prioritarios | `[Computador de oficina del cliente]` |
| Integraciones | `[Email, pagos, SSO, ERP, CRM, mapas, calendarios, etc.]` |
| Datos sensibles | `Balances financieros, RUT de representantes, certificados laborales, ofertas económicas` |
| Requisitos regulatorios | `Ley de Protección de Datos Personales, estándares de auditoría ISO 27001 (firma electrónica, Ley 19.799: solo FES para aceptaciones y declaraciones; la FEA nativa queda fuera de alcance, ver No objetivos)` |

## 7. Alcance funcional

> Esta sección se completó a partir de `Prototipo/Plataforma_Licitaciones_funcionalidades_y_prompt.md`, que describe las funcionalidades ya construidas en el prototipo `Prototipo/TenderSecure.html` (rol mandante: la empresa que convoca licitaciones y revisa/valida la documentación de sus proveedores).
>
> **Portal de proveedores:** es parte del MVP (el proveedor ve requisitos y plazos y sube sus documentos), pero **no está construido en el prototipo actual**: el prototipo solo tiene las pantallas del mandante, y el portal aparece únicamente como destino de los correos y recordatorios.

### Módulos del producto

| Módulo | Propósito | Actor principal | Prioridad |
| --- | --- | --- | --- |
| `Acceso y cuenta` | `Autenticación, recuperación de contraseña y aceptación de invitación de usuarios del mandante; gestión de trabajadores y roles.` | `ADMIN` | `MVP` |
| `Licitaciones` | `Crear, importar, listar y filtrar licitaciones, con indicadores de avance y alertas; publicarlas, modificarlas y cerrarlas.` | `ADMIN / GESTOR` | `MVP` |
| `Expediente y solicitudes de proveedor` | `Revisar, aprobar/rechazar documentos de proveedores y validar proveedores por licitación.` | `ADMIN / GESTOR / REVISOR` | `MVP` |
| `Biblioteca documental` | `Mantener tipos de documento, sus plantillas, vigencias/reglas normativas, documentos tipo del mandante y vencimientos.` | `Administrador` | `MVP` |
| `Auditoría` | `Registrar y consultar todos los eventos del sistema de forma inalterable.` | `ADMIN / AUDITOR` | `MVP` |
| `Invitaciones y postulaciones` | `Invitar proveedores, aceptar o declinar, cargar documentos y enviar la postulación (incluye el portal de proveedores).` | `GESTOR / PROVEEDOR` | `[Por definir]` (el portal es MVP) |
| `Consultas y aclaraciones` | `Recibir preguntas de los participantes y publicar las respuestas para todos.` | `GESTOR / PROVEEDOR` | `[Por definir]` |
| `Plataforma` | `Dar de alta, suspender y reactivar organizaciones mandantes.` | `PLATFORM_ADMIN` | `[Por definir]` |

### Requerimientos funcionales

Usa IDs estables. No reutilices IDs eliminados.

> Los IDs RF-11 a RF-18 corresponden exactamente a los comentarios `(RF-xx)` presentes en el código del prototipo (`Prototipo/TenderSecure.html`). Los IDs RF-01 a RF-10 cubren el resto de las funcionalidades descritas en el documento de origen que no llevan una etiqueta explícita allí. Los IDs RF-19 a RF-31 provienen de las reglas de negocio (RN-1 a RN-6) y de las historias de usuario, más abajo en esta sección; su prioridad está por definir.

| ID | Módulo | Requerimiento | Prioridad | Estado |
| --- | --- | --- | --- | --- |
| RF-01 | Acceso y cuenta | El sistema debe permitir iniciar sesión con correo y contraseña, validando campos vacíos/formato inválido y mostrando estado de carga y error de credenciales. | Must | Implementado en prototipo |
| RF-02 | Acceso y cuenta | El sistema debe permitir recuperar la contraseña en 4 pasos (correo, aviso de envío, nueva contraseña con reglas visibles, confirmación). | Must | Implementado en prototipo |
| RF-03 | Acceso y cuenta | El sistema debe permitir aceptar una invitación (nombre, contraseña, términos) y configurar preferencias de notificación, ingresando luego con el rol que le asignó el `ADMIN`. | Must | Parcial en prototipo (siempre ingresa como solo lectura) |
| RF-04 | Acceso y cuenta | El sistema debe aplicar los roles fijos y la matriz de permisos de la sección 5. El `AUDITOR` consulta y exporta sin poder modificar, con un aviso permanente. | Must | Parcial en prototipo (solo tiene Administrador y Solo lectura) |
| RF-05 | Licitaciones | El sistema debe listar las licitaciones con filtros por etapa, búsqueda por nombre/código/tipo, filtro por responsable, y alertas automáticas (proveedor válido con documento vencido, solicitudes por atender, licitación sin solicitudes). | Must | Implementado en prototipo |
| RF-06 | Expediente y solicitudes de proveedor | El sistema debe mostrar el expediente de una licitación con indicadores de avance y las pestañas Proveedores, Documentos exigidos, Hitos y Actividad. | Must | Implementado en prototipo |
| RF-07 | Expediente y solicitudes de proveedor | El sistema debe mostrar una cola de trabajo global con todas las solicitudes de todas las licitaciones, filtrable y ordenada por prioridad. | Must | Implementado en prototipo |
| RF-08 | Biblioteca documental | El sistema debe enmascarar los campos del mandante y el contenido de los documentos tipo, exigiendo reautenticación con la contraseña de sesión para verlos o editarlos, con bloqueo automático tras un tiempo configurable. | Must | Implementado en prototipo |
| RF-09 | Acceso y cuenta | El sistema debe notificar al usuario (documentos subidos para revisar, proveedores listos para validar, documentos vencidos o por vencer) y permitir marcarlas como leídas. | Must | Implementado en prototipo |
| RF-10 | Auditoría | El sistema debe registrar de forma inalterable (solo inserción) toda acción relevante (documentos, licitaciones, plantillas, configuración, firmas, sesiones, permisos), con fecha/hora, usuario, acción, objeto, licitación, IP y huella. | Must | Implementado en prototipo |
| RF-11 | Licitaciones | El sistema debe permitir importar licitaciones desde un archivo Excel/CSV usando una plantilla descargable, validando cada fila con una vista previa (KPIs y errores) y confirmando la importación solo de las licitaciones válidas. | Must | Implementado en prototipo |
| RF-12 | Licitaciones | El sistema debe permitir crear una nueva licitación en estado `BORRADOR` con código automático o editable, tipo, nombre, cierre de recepción (no anterior a hoy), responsable y un checklist de documentos exigidos por categoría. | Must | Implementado en prototipo |
| RF-13 | Expediente y solicitudes de proveedor | El sistema debe permitir gestionar las postulaciones (solicitudes) de proveedores a una licitación, aprobar, observar o rechazar cada documento, y marcar a un proveedor como válido (postulación `HABILITADA`) solo cuando todos sus documentos obligatorios estén aprobados y vigentes, bloqueando la validación y listando lo faltante en caso contrario. | Must | Parcial en prototipo (sin el veredicto `OBSERVADO`) |
| RF-14 | Biblioteca documental | El sistema debe permitir mantener campos guardados del mandante y documentos tipo (textos con campos variables) para generar automáticamente, por licitación, los documentos exigidos a partir de esos campos y los datos de la licitación. | Must | Implementado en prototipo |
| RF-15 | Biblioteca documental | El sistema debe permitir configurar, por tipo de documento exigido, una plantilla con formato modelo descargable, formato aceptado, firma requerida, instrucciones para el proveedor y criterios de revisión editables. | Must | Implementado en prototipo |
| RF-16 | Biblioteca documental | El sistema debe permitir editar, por tipo de documento, la vigencia en días (vacío = no vence) y los días de aviso previos al vencimiento. | Must | Implementado en prototipo |
| RF-17 | Biblioteca documental | El sistema debe validar la vigencia y el aviso de cada tipo de documento contra reglas normativas (ley) o de política de compras de la empresa (máximo o mínimo de días), impidiendo guardar mientras existan errores. | Must | Implementado en prototipo |
| RF-18 | Biblioteca documental | El sistema debe identificar los documentos aprobados de proveedores que están vencidos o por vencer, generar un aviso automático según los días de aviso configurados y permitir solicitar la actualización al proveedor. | Must | Implementado en prototipo |
| RF-19 | Plataforma | El sistema debe permitir a `PLATFORM_ADMIN` dar de alta organizaciones mandantes con su primer `ADMIN`, suspenderlas y reactivarlas, sin acceder a sus licitaciones ni documentos (HU-00). | `[Por definir]` | Pendiente |
| RF-20 | Acceso y cuenta | El sistema debe permitir al `ADMIN` invitar, editar y desactivar trabajadores, con un cargo informativo y un único rol, impidiendo desactivar o degradar al último `ADMIN` activo (HU-01, RN-1). | `[Por definir]` | Pendiente |
| RF-21 | Licitaciones | El sistema debe permitir publicar una licitación (`BORRADOR` -> `ABIERTA`) solo si cumple los requisitos mínimos y su cronograma es coherente (HU-02, RN-2). | `[Por definir]` | Pendiente |
| RF-22 | Licitaciones | El sistema debe permitir asignar responsables a una licitación y, opcionalmente, un revisor específico por requisito documental (HU-02, HU-05, RN-1). | `[Por definir]` | Pendiente |
| RF-23 | Licitaciones | El sistema debe exigir justificación, registrar en auditoría y notificar a los proveedores aceptados toda prórroga o cambio de requisitos en una licitación `ABIERTA` (RN-2). | `[Por definir]` | Pendiente |
| RF-24 | Licitaciones | El sistema debe ejecutar por reloj los cierres de recepción y de subsanación, y la expiración de invitaciones y documentos (RN-2, RN-3, RN-5). | `[Por definir]` | Pendiente |
| RF-25 | Licitaciones | El sistema debe permitir cerrar una licitación como `ADJUDICADA` (un único ganador `HABILITADA`), `DESIERTA` o `CANCELADA`, notificar el resultado y dejarla en solo lectura (RN-2). | `[Por definir]` | Pendiente |
| RF-26 | Consultas y aclaraciones | El sistema debe permitir, si la etapa está activa, que los proveedores aceptados envíen consultas y que las respuestas se publiquen para todos sin revelar quién preguntó (RN-2). | `[Por definir]` | Pendiente |
| RF-27 | Invitaciones y postulaciones | El sistema debe permitir invitar proveedores por RUT y correo con plazo de expiración, y revocar invitaciones pendientes con motivo (HU-03, RN-3). | `[Por definir]` | Pendiente (simulado en prototipo) |
| RF-28 | Invitaciones y postulaciones | El sistema debe mostrar al proveedor una vista previa de la licitación y permitirle aceptar o declinar la invitación; al aceptar se crea su postulación (HU-03, RN-3). | `[Por definir]` | Pendiente |
| RF-29 | Invitaciones y postulaciones | El sistema debe permitir al proveedor cargar versiones inmutables de sus documentos, rechazando las que no superen los filtros técnicos y de vigencia (HU-04, RN-5). | `[Por definir]` | Pendiente |
| RF-30 | Invitaciones y postulaciones | El sistema debe permitir enviar la postulación solo con el 100 % de los documentos obligatorios cargados y una declaración de responsabilidad con FES (HU-04, RN-4). | `[Por definir]` | Pendiente |
| RF-31 | Invitaciones y postulaciones | El sistema debe enviar recordatorios al proveedor antes del cierre de recepción y alertar al `GESTOR` sobre postulaciones con avance bajo (RN-4). | `[Por definir]` | Pendiente |

### Detalle por requerimiento

> En RF-11 a RF-13, "administrador" es cualquier rol con permiso para la acción según la matriz de la sección 5.

#### RF-11 — Importar licitaciones desde Excel

**Descripción:**
El sistema debe permitir importar licitaciones masivamente desde un archivo Excel/CSV (plantilla descargable con hoja de ejemplo e instrucciones), validando el archivo fila por fila antes de confirmar la importación.

**Actores:**
`ADMIN` o `GESTOR` (primario).

**Precondiciones:**

- El administrador cuenta con un archivo .xlsx, .xls o .csv de hasta 5 MB con las columnas esperadas (Código, Nombre, Tipo de licitación, Responsable, Cierre de recepción, Etapa, Fecha de etapa, Estado de etapa).

**Flujo principal:**

1. El administrador descarga la plantilla y la completa (una fila por etapa de cada licitación).
2. Sube el archivo a la plataforma.
3. El sistema valida cada fila y muestra una vista previa con KPIs (licitaciones listas, etapas, licitaciones con errores) y el detalle de cada error.
4. El administrador confirma la importación.
5. El sistema crea solo las licitaciones válidas, con la plantilla de documentos correspondiente a su tipo.

**Flujos alternativos / errores:**

- Fila con código ya existente, fecha inválida, tipo inexistente, responsable desconocido o columnas/datos faltantes: la fila se marca con error y su licitación no se importa.

**Criterios de aceptación BDD:**

- **Dado** un archivo válido según la plantilla, **cuando** el administrador confirma la importación, **entonces** el sistema crea las licitaciones válidas con su plantilla de documentos.
- **Dado** un archivo con filas inválidas, **cuando** se genera la vista previa, **entonces** el sistema lista los errores por fila y solo importa las licitaciones sin errores.

#### RF-12 — Crear nueva licitación

**Descripción:**
El sistema debe permitir crear una licitación individual con sus datos básicos y el checklist de documentos exigidos al proveedor.

**Actores:**
`ADMIN` o `GESTOR` (primario).

**Precondiciones:**

- El administrador tiene sesión iniciada con permisos de edición.

**Flujo principal:**

1. El administrador abre "Nueva licitación" y completa tipo, nombre, cierre de recepción y responsable (el código se genera automáticamente y se puede editar).
2. Selecciona los documentos exigidos al proveedor, a partir de una selección sugerida por tipo o a mano, marcando los propios del rubro.
3. Opcionalmente deja activa la generación de documentos tipo al crear.
4. El sistema guarda la licitación en estado `BORRADOR`. Para publicarla debe cumplir los requisitos mínimos de RN-2.

**Flujos alternativos / errores:**

- Si el cierre de recepción ingresado es anterior a hoy, o no se selecciona ningún documento exigido, el sistema rechaza la creación.

**Criterios de aceptación BDD:**

- **Dado** datos válidos y al menos un documento exigido seleccionado, **cuando** el administrador confirma, **entonces** la licitación se crea y queda visible en el listado.
- **Dado** un cierre de recepción anterior a hoy, **cuando** el administrador intenta guardar, **entonces** el sistema rechaza la creación y muestra el error.

#### RF-13 — Gestión y validación de solicitudes de proveedor

**Descripción:**
El sistema debe permitir revisar los documentos de cada solicitud de proveedor y marcarlo como válido solo cuando todos los documentos obligatorios estén aprobados y vigentes. "Proveedor válido" equivale a una postulación en estado `HABILITADA` (RN-4).

**Actores:**
`ADMIN`, `GESTOR` o `REVISOR` (primario), Proveedor (secundario, mediante carga de documentos).

**Precondiciones:**

- Existe una licitación con al menos una solicitud de proveedor.

**Flujo principal:**

1. El administrador abre la solicitud de un proveedor y revisa cada documento exigido.
2. Aprueba (confirmando los criterios de revisión de la plantilla), observa (con comentario, si es corregible) o rechaza de forma definitiva (indicando motivo) cada documento.
3. Cuando todos los documentos obligatorios están aprobados y vigentes, el sistema habilita "Marcar como proveedor válido".
4. El administrador confirma la validación.

**Flujos alternativos / errores:**

- Si falta algún documento obligatorio aprobado o vigente, el sistema bloquea la validación y muestra en un modal la lista de lo que falta.
- Un proveedor validado deja de estarlo si un documento obligatorio vence (la postulación vuelve a `CON_OBSERVACIONES`) o si el `GESTOR` asignado o `ADMIN` lo descalifica con motivo (`DESCALIFICADA`).

**Criterios de aceptación BDD:**

- **Dado** que todos los documentos obligatorios de un proveedor están aprobados y vigentes, **cuando** el administrador confirma la validación, **entonces** el proveedor queda marcado como válido.
- **Dado** que falta al menos un documento obligatorio aprobado o vigente, **cuando** el administrador intenta validar al proveedor, **entonces** el sistema bloquea la acción y lista los documentos faltantes.

#### RF-14 — Documentos tipo y campos del mandante

**Descripción:**
El sistema debe permitir mantener los campos guardados del mandante y documentos tipo con campos variables, para generar automáticamente los documentos exigidos de cada licitación.

**Actores:**
Administrador (primario).

**Precondiciones:**

- Existen campos del mandante guardados y al menos un documento tipo configurado, asociado a un tipo de documento exigido.

**Flujo principal:**

1. El administrador edita o agrega campos del mandante (empresa, representante legal, contacto, condiciones comerciales).
2. Edita el texto base de un documento tipo insertando campos del mandante, de la licitación o del proveedor.
3. Desde una licitación, genera los documentos tipo correspondientes; el sistema reemplaza los campos con los datos del mandante y de la licitación, dejando los del proveedor para que este los complete.

**Flujos alternativos / errores:**

- Si el texto del documento tipo contiene un campo desconocido, el sistema impide guardarlo.
- Si faltan campos para generar el documento de una licitación, el sistema no permite generarlo.

**Criterios de aceptación BDD:**

- **Dado** un documento tipo sin campos desconocidos y con todos los campos requeridos completos, **cuando** el administrador genera el documento para una licitación, **entonces** el sistema produce el archivo versionado con los datos reemplazados.
- **Dado** un documento tipo con un campo desconocido, **cuando** el administrador intenta guardarlo, **entonces** el sistema lo impide.

#### RF-15 — Plantilla de cada tipo de documento

**Descripción:**
El sistema debe permitir configurar, por cada tipo de documento exigido, una plantilla con su formato modelo, formato aceptado, firma requerida, instrucciones y criterios de revisión.

**Actores:**
Administrador (primario).

**Precondiciones:**

- Existe un tipo de documento al cual asociar la plantilla.

**Flujo principal:**

1. El administrador abre la plantilla de un tipo de documento.
2. Sube o reemplaza el formato modelo descargable.
3. Define el formato aceptado, si requiere firma, las instrucciones para el proveedor y los criterios de revisión (agregar/quitar).
4. El sistema guarda la plantilla, indicando si el formato se genera automáticamente desde un documento tipo asociado.

**Criterios de aceptación BDD:**

- **Dado** una plantilla con sus datos completos, **cuando** el administrador la guarda, **entonces** queda disponible para que el proveedor y el revisor la consulten.

#### RF-16 — Vigencia y aviso de los tipos de documento

**Descripción:**
El sistema debe permitir editar, por tipo de documento, la vigencia en días y los días de aviso previos al vencimiento.

**Actores:**
Administrador (primario).

**Precondiciones:**

- Existe un tipo de documento sobre el cual editar la vigencia.

**Flujo principal:**

1. El administrador edita la vigencia en días (vacío = no vence) y los días de aviso de un tipo de documento.
2. El sistema recalcula los estados de vencimiento de los documentos de proveedores asociados a ese tipo.

**Flujos alternativos / errores:**

- Si los días de aviso son mayores o iguales a la vigencia, el sistema marca error y bloquea el guardado (ver RF-17).

**Criterios de aceptación BDD:**

- **Dado** una vigencia y un aviso válidos (aviso menor que vigencia), **cuando** el administrador guarda, **entonces** el sistema actualiza el plazo y recalcula los vencimientos.

#### RF-17 — Validación normativa de vigencia y aviso

**Descripción:**
El sistema debe validar la vigencia y el aviso de cada tipo de documento contra una regla normativa (ley) o de política de compras de la empresa, de máximo o mínimo de días.

**Actores:**
Administrador (primario).

**Precondiciones:**

- El tipo de documento tiene una regla asociada (ley o política) o no tiene regla.

**Flujo principal:**

1. El administrador ingresa o modifica la vigencia y el aviso de un tipo de documento.
2. El sistema evalúa el valor contra la regla asociada y muestra "Cumple la ley", "Cumple la política", "Sin regla" o "No cumple" con su motivo.
3. Si no hay errores, habilita "Validar y guardar".

**Flujos alternativos / errores:**

- Si el valor no cumple la regla, o el aviso no es menor que la vigencia, el sistema bloquea el guardado y muestra el motivo.

**Criterios de aceptación BDD:**

- **Dado** un valor de vigencia/aviso que cumple la regla asociada, **cuando** el administrador valida, **entonces** el sistema permite guardar.
- **Dado** un valor que no cumple la regla, **cuando** el administrador intenta guardar, **entonces** el sistema lo bloquea y muestra el motivo de incumplimiento.

#### RF-18 — Vencimientos de documentos de proveedores

**Descripción:**
El sistema debe identificar los documentos aprobados de proveedores que están vencidos o por vencer, generar un aviso automático y permitir solicitar su actualización.

**Actores:**
Administrador (primario), Proveedor (destinatario del aviso).

**Precondiciones:**

- Existen documentos aprobados de proveedores con fecha de vencimiento calculable.

**Flujo principal:**

1. El sistema calcula, para cada documento aprobado, su estado ("Venció hace X días", "Vence en X días" o "Vigente") según su vigencia y días de aviso.
2. Muestra la lista de documentos que requieren acción o todos los que tienen vencimiento, con filtros.
3. El administrador puede enviar "Pedir actualización" al contacto del proveedor.

**Flujos alternativos / errores:**

- Si se cambia el plazo (vigencia/aviso) de un tipo de documento, el sistema recalcula la lista de vencimientos.

**Criterios de aceptación BDD:**

- **Dado** un documento aprobado cuya fecha de vencimiento calculada ya pasó, **cuando** se consulta la pestaña de vencimientos, **entonces** el sistema lo muestra como vencido con los días transcurridos.
- **Dado** un documento próximo a vencer dentro de los días de aviso configurados, **cuando** se consulta la pestaña de vencimientos, **entonces** el sistema lo incluye en "Requieren acción" con la fecha del aviso automático.

> Los requerimientos RF-01 a RF-10 no llevan detalle BDD expandido porque no están etiquetados como tales en el código del prototipo; su descripción en la tabla resume el comportamiento documentado en `Prototipo/Plataforma_Licitaciones_funcionalidades_y_prompt.md` (secciones 1, 2, 6 y 10).

### Reglas de negocio

#### RN-1 — Asignación, aprobación y "Día Cero"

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

#### RN-2 — Ciclo de vida de la licitación

##### Principios

1. **Enfoque exclusivo en licitaciones privadas:** El proceso es por invitación directa del mandante; no existe publicación abierta ni postulación espontánea de terceros.
2. **Separación de dimensiones:** El sistema distingue tres niveles independientes de avance:
   - **Etapas del cronograma (Hitos):** calendario temporal del proceso.
   - **Macro-estado de la licitación:** estado global que define qué acciones están permitidas o bloqueadas.
   - **Micro-estado de cada postulación:** avance individual de cada proveedor invitado.
3. **Adjudicación única sin excepciones:** Una licitación privada finalizada con éxito se adjudica a **un único proveedor ganador**, cuya postulación debe encontrarse en estado `HABILITADA` (100 % de requisitos obligatorios aprobados y vigentes). Ningún rol puede saltarse esta regla.
4. **Igualdad de condiciones y confidencialidad:** Ningún proveedor conoce quiénes son los demás oferentes ni el estado de sus expedientes. Toda aclaración, prórroga o modificación de reglas durante el proceso se comunica a todos los participantes aceptados por igual.

##### Clasificación en dos niveles

Para organizar el historial, facilitar filtros en el panel y estructurar requisitos según el tipo de contrato, cada licitación se clasifica en dos niveles:

1. **Tipo de licitación (lista fija — obligatorio):** define la naturaleza del contrato.
   - `SERVICIOS` (mantención, aseo, seguridad, TI, consultoría)
   - `OBRAS` (construcción, remodelación, infraestructura)
   - `SUMINISTRO` (compra de bienes, insumos, equipamiento)
   - `ARRIENDO` (maquinaria, flota, espacios)
   - `OTRO`
2. **Categoría / Rubro (opcional y configurable por organización):** etiqueta libre o catálogo propio de cada empresa mandante (ej. _"Logística"_, _"TI y Software"_, _"Obras Civiles"_, _"Mantención"_) para agrupar procesos según su industria.

##### Requisitos mínimos para publicar (`BORRADOR` -> `ABIERTA`)

Una licitación no puede pasar de `BORRADOR` a `ABIERTA` mientras no cuente con:

- **Código / Folio único dentro de la organización** (ej. `LIC-2026-001`, autogenerado o editable).
- **Título** y **descripción del alcance**.
- **Tipo de licitación** seleccionado.
- **Al menos 1 responsable interno** asignado.
- **Al menos 1 requisito documental obligatorio ("Día Cero")** configurado.
- **Cronograma válido** con fechas cronológicamente coherentes.

##### Etapas del cronograma e hitos

Toda licitación privada se estructura en **6 etapas secuenciales**. La etapa de _Consultas y aclaraciones_ es opcional y el `GESTOR` asignado (o `ADMIN`) decide si activarla al configurar el proceso.

| # | Etapa | Qué ocurre en la práctica | Hito de cierre (Compuerta) |
| --- | --- | --- | --- |
| **0** | **Preparación interna** | El `GESTOR` asignado (o `ADMIN`) configura folio, alcance, tipo/rubro, cronograma, lista de requisitos documentales ("Día Cero" y complementarios) y asigna a los responsables y revisores internos. | **Publicación / Apertura:** la licitación pasa a `ABIERTA` y se habilita el envío de invitaciones. |
| **1** | **Convocatoria e invitaciones** | Se invitan proveedores por RUT y correo. Cada oferente revisa la vista previa de requisitos y decide si acepta o declina participar (detalle en RN-3). | **Vencimiento de invitaciones:** caducan las invitaciones sin respuesta (`EXPIRADA`). |
| **2** | **Consultas y aclaraciones** _(opcional)_ | Los proveedores que aceptaron la invitación envían preguntas sobre bases o requisitos. El `GESTOR` asignado (o `ADMIN`) responde y publica las aclaraciones para todos los participantes aceptados, manteniendo anónimo quién preguntó. | **Cierre de consultas:** se bloquean nuevas preguntas para estabilizar las reglas del proceso. |
| **3** | **Recepción documental ("Día Cero")** | Los proveedores aceptados cargan sus documentos (sujetos a filtros de higiene técnica y vigencia) y envían formalmente su postulación completa con declaración de responsabilidad. | **Cierre de recepción (`cierre_recepcion`):** se cierra la ventana de carga inicial; quien no envió el 100 % obligatorio pasa automáticamente a `FUERA_DE_PLAZO`. |
| **4** | **Evaluación y subsanación** | Cada `REVISOR` asignado (o responsable habilitado) valida los documentos correspondientes. Si detecta un reparo corregible, marca el archivo como `OBSERVADO` y habilita la carga de una nueva versión dentro del plazo permitido. | **Cierre de evaluación (`cierre_evaluacion`):** queda definido qué postulaciones cumplen el 100 % (`HABILITADA`) y cuáles quedan en `DESCALIFICADA`. |
| **5** | **Adjudicación y cierre** | Con las postulaciones habilitadas, el `GESTOR` asignado (o `ADMIN`) selecciona al único proveedor ganador, registra la resolución y el sistema notifica el resultado a los participantes. | **Cierre definitivo:** la licitación pasa a solo lectura permanente y queda sellada para auditoría. |

_Nota sobre revisión temprana:_ El `GESTOR` asignado (o `ADMIN`) puede habilitar opcionalmente la **revisión temprana**, permitiendo que los revisores comiencen a evaluar postulaciones que **ya pasaron a estado `ENVIADA`** durante `ABIERTA` (nunca mientras siguen en `EN_CARGA`), sin alterar la compuerta automática de `cierre_recepcion`.

##### Macro-estados de la licitación

Los macro-estados gobiernan el comportamiento global del proceso:

- **Flujo principal:** `BORRADOR` -> `ABIERTA` -> `EN_EVALUACION` -> `ADJUDICADA` o `DESIERTA`
- **Cierre anticipado:** desde `BORRADOR`, `ABIERTA` o `EN_EVALUACION` se puede pasar a `CANCELADA`

| Estado | Significado operativo | Reglas de operación |
| --- | --- | --- |
| **`BORRADOR`** | En configuración interna. Invisible para proveedores. | El `GESTOR` asignado o `ADMIN` edita libremente folio, requisitos, fechas, tipo/rubro y responsables. No se pueden enviar invitaciones todavía. |
| **`ABIERTA`** | Proceso activo (cubre convocatoria, consultas opcionales y recepción). | Se envían invitaciones, se atienden consultas y los oferentes cargan sus expedientes. **Modificaciones en curso:** si el `GESTOR` asignado o `ADMIN` cambia una fecha o requisito estando `ABIERTA`, el sistema exige justificación obligatoria, lo registra en auditoría y notifica a todos los proveedores aceptados. |
| **`EN_EVALUACION`** | Venció `cierre_recepcion`; comienza la revisión formal. | Se bloquean nuevas invitaciones y envíos iniciales. Los revisores aprueban, observan o rechazan documentos. Solo se permite subir nuevas versiones a proveedores con documentos `OBSERVADO`s o `VENCIDO`s dentro del plazo de subsanación. |
| **`ADJUDICADA`** | Proceso finalizado con **un único proveedor ganador**. | **Solo lectura total** para todos los roles. Solo se permite consultar, descargar documentos y revisar la bitácora de auditoría. |
| **`DESIERTA`** | Proceso finalizado **sin ganador** (ej. ningún oferente llegó a `HABILITADA` o ninguna oferta cumplió los criterios). | **Solo lectura total.** Exige motivo registrado en auditoría para respaldar decisiones internas o abrir un nuevo proceso. |
| **`CANCELADA`** | Proceso detenido anticipadamente por decisión del mandante antes de adjudicar (ej. cambio de presupuesto o alcance). | **Solo lectura total.** Exige motivo obligatorio del `GESTOR` asignado o `ADMIN` y notifica automáticamente a los proveedores activos. |

##### Reglas automáticas de protección al mandante

1. **Cronología coherente:** El sistema impide guardar o publicar una licitación con fechas invertidas. Debe cumplirse estrictamente: `apertura < cierre_consultas (si aplica) < cierre_recepcion < cierre_evaluacion <= fecha_estimada_adjudicacion`.
2. **Prórroga de plazos:** Una fecha límite solo puede **extenderse hacia adelante** mientras la etapa siga activa. Si ya existen proveedores aceptados, **nunca** puede acortarse un plazo. Toda prórroga exige justificación obligatoria en auditoría y notifica automáticamente a todos los proveedores aceptados.
3. **Cierre automático por reloj:** Al cumplirse la fecha y hora exacta de `cierre_recepcion`, el sistema pasa la licitación a `EN_EVALUACION` sin depender de acción manual del `GESTOR`, marca como `EXPIRADA` toda invitación que siga `PENDIENTE` y marca como `FUERA_DE_PLAZO` a toda postulación que siga en `EN_CARGA`.
4. **Cierre de subsanación:** Si llega la fecha de `cierre_evaluacion` y una postulación sigue en `CON_OBSERVACIONES` sin haber subsanado y obtenido aprobación en todos sus requisitos obligatorios, queda impedida de pasar a `HABILITADA` y deriva en `DESCALIFICADA`.
5. **Candado de adjudicación única:** El sistema solo permite pasar una licitación a `ADJUDICADA` seleccionando **exactamente 1 postulación** que se encuentre en estado `HABILITADA`. Si ninguna postulación está `HABILITADA`, la licitación solo puede cerrarse como `DESIERTA` o `CANCELADA`.
6. **Notificación automática de cierre:** Al pasar a `ADJUDICADA`, `DESIERTA` o `CANCELADA`, el sistema notifica el resultado a todos los proveedores que aceptaron participar y bloquea cualquier edición posterior.

#### RN-3 — Invitación de proveedores

##### Principios

1. **Segregación de funciones:** Quien convoca a los oferentes (`GESTOR` asignado o `ADMIN`) está separado de quien evalúa exclusivamente los antecedentes (`REVISOR`). Un `REVISOR` nunca puede invitar ni revocar proveedores.
2. **Identidad por RUT:** En licitaciones privadas, la identidad real del oferente es el **RUT de la empresa**, no el correo electrónico de un ejecutivo. Esto evita duplicados si cambia el contacto comercial.
3. **Consentimiento explícito y trazable:** Ningún proveedor entra automáticamente a una licitación. Incluso si ya tiene cuenta en TenderSecure, debe aceptar o declinar formalmente la invitación para dejar registro auditable.
4. **Protección activa del mandante ("Día Cero"):** El sistema impide que el mandante pierda tiempo revisando expedientes incompletos o adjudique contratos con documentación faltante, vencida o técnicamente inválida.

##### Requisitos previos para invitar

Un `GESTOR` (en una licitación donde figura como responsable) o un `ADMIN` solo puede enviar invitaciones cuando la licitación cumple todas estas condiciones:

- La licitación se encuentra en estado **`ABIERTA`** (no en `BORRADOR`, `EN_EVALUACION` ni cerrada).
- Cumple todos los requisitos mínimos de publicación (folio único, título/alcance, tipo de licitación, al menos un responsable interno, al menos un requisito obligatorio de "Día Cero" y cronograma válido con fecha de `cierre_recepcion` vigente).

##### Datos que ingresa el `GESTOR` o `ADMIN`

- **RUT de la empresa proveedora** (obligatorio).
- **Correo electrónico de contacto** (obligatorio).
- **Nombre de referencia** (opcional).
- **Plazo de expiración de la invitación** (`X` días). Regla: la fecha de expiración nunca puede ser posterior a la fecha de `cierre_recepcion` de la licitación.

##### Qué ve el proveedor _antes_ de aceptar

Al recibir el correo con el enlace (o al ver la notificación en su panel si ya tiene cuenta), el proveedor accede a una **vista previa resumida** que le permite decidir con criterio si participa:

- Nombre de la empresa mandante que invita.
- Código/folio, nombre, tipo y descripción breve de la licitación.
- Fecha límite para responder la invitación y fecha de `cierre_recepcion`.
- **Lista de nombres de los documentos exigidos** (para evaluar si puede cumplir antes de comprometerse).
- Acciones disponibles: **Aceptar invitación** o **Declinar participación**.

_Restricción:_ Mientras la invitación no sea aceptada, el proveedor **no puede** subir archivos, enviar consultas, ver el detalle interno de etapas ni interactuar con los revisores.

##### Estados de la invitación

Toda invitación atraviesa uno de estos cinco estados:

| Estado | Significado | Reglas y efectos |
| --- | --- | --- |
| **`PENDIENTE`** | Invitación enviada, esperando respuesta del proveedor. | El proveedor ve la vista previa. Puede aceptar o declinar. El `GESTOR` asignado o `ADMIN` puede revocarla. |
| **`ACEPTADA`** | El proveedor confirmó su intención de participar. | Si es nuevo, crea su cuenta (contraseña y razón social/RUT). Si ya existe, confirma con su sesión. Se crea su **Postulación (expediente)** en estado **`EN_CARGA`** y queda registrada la fecha/hora de aceptación en auditoría. |
| **`DECLINADA`** | El proveedor decidió no participar (con motivo opcional). | Se detienen todos los recordatorios automáticos y se notifica al `GESTOR`. No se crea expediente. |
| **`EXPIRADA`** | Vencieron los `X` días configurados o llegó `cierre_recepcion` sin respuesta. | El enlace queda inhabilitado y el proveedor ya no puede aceptar, salvo que el `GESTOR` envíe una nueva invitación mientras la licitación siga `ABIERTA`. |
| **`REVOCADA`** | El `GESTOR` asignado o `ADMIN` canceló manualmente la invitación mientras estaba `PENDIENTE`. | Requiere motivo registrado en auditoría. El proveedor pierde acceso a la vista previa. |

**Regla de inmutabilidad tras la aceptación:** Una vez que la invitación pasa a `ACEPTADA`, **ya no puede ser revocada**. Si el mandante decide retirar a un oferente que ya aceptó o subió documentos, debe pasar su postulación a **`DESCALIFICADA`** dejando motivo obligatorio en la bitácora para preservar la trazabilidad completa.

#### RN-4 — Postulación (expediente del proveedor)

##### Micro-estados

Cada postulación nace únicamente cuando el proveedor **acepta** su invitación (`ACEPTADA`) y evoluciona de forma independiente a la de los demás oferentes:

| Estado | Significado | Transiciones y efectos |
| --- | --- | --- |
| **`EN_CARGA`** | El proveedor aceptó la invitación y está subiendo o reemplazando archivos en borrador. | No puede enviar su postulación mientras falte algún documento obligatorio de "Día Cero" válido y vigente. |
| **`ENVIADA`** | El proveedor cargó el 100 % obligatorio y confirmó el envío formal (con declaración de responsabilidad) antes de `cierre_recepcion`. | Pasa a bandeja de evaluación al iniciar `EN_EVALUACION` (o de inmediato si está activa la revisión temprana). |
| **`FUERA_DE_PLAZO`** | Llegó la fecha exacta de `cierre_recepcion` y la postulación seguía en `EN_CARGA`. | Se bloquea automáticamente. No entra a evaluación de los revisores. |
| **`EN_REVISION`** | Los responsables internos están validando los documentos del expediente. | Puede derivar en `CON_OBSERVACIONES`, `HABILITADA` o `DESCALIFICADA`. |
| **`CON_OBSERVACIONES`** | Al menos un documento obligatorio fue marcado `OBSERVADO` por un revisor o pasó automáticamente a `VENCIDO`. | Habilita al proveedor a subir una nueva versión del archivo afectado mientras la licitación siga `ABIERTA` (si hubo revisión temprana) o dentro del plazo de evaluación/subsanación. |
| **`HABILITADA`** | **100 % de los requisitos obligatorios están `APROBADO`s y vigentes.** | Único estado que permite seleccionar al proveedor como ganador. Si un documento obligatorio pasa a `VENCIDO` antes de adjudicar, pierde automáticamente este estado y vuelve a `CON_OBSERVACIONES`. |
| **`DESCALIFICADA`** | Tiene al menos un documento obligatorio `RECHAZADO` (definitivo), no subsanó a tiempo antes de `cierre_evaluacion`, o fue retirada/descalificada por el `GESTOR` asignado o `ADMIN` con motivo obligatorio en auditoría. | Queda fuera de la adjudicación de forma definitiva. |
| **`ADJUDICADA`** | Postulación seleccionada como ganadora única de la licitación. | Estado final inmutable tras el cierre. |
| **`NO_ADJUDICADA`** | Postulación que participó pero no resultó seleccionada como ganadora. | Estado final inmutable tras el cierre. |

##### Barreras de protección "Día Cero"

Una vez creada la postulación en estado **`EN_CARGA`**, el sistema aplica cinco barreras progresivas para evitar procesos incompletos:

1. **Envío "todo o nada" (Compuerta de presentación):**
   - El proveedor puede subir archivos de forma gradual y reemplazar versiones mientras su expediente esté en **`EN_CARGA`**.
   - El botón **"Enviar postulación"** permanece **bloqueado** hasta que el 100 % de los requisitos marcados como obligatorios ("Día Cero") tenga un archivo válido cargado.
   - Al enviarla correctamente antes del cierre, la postulación pasa a **`ENVIADA`**.
   - Si llega la fecha exacta de `cierre_recepcion` y el expediente sigue en `EN_CARGA`, el sistema lo marca automáticamente como **`FUERA_DE_PLAZO`**. Ese expediente queda bloqueado y no entra a la bandeja de evaluación de los revisores.

2. **Bloqueo por documento vencido al momento de subir:** para requisitos que exigen vigencia (ej. certificados tributarios, vigencia de poderes, boletas de garantía), el proveedor declara la fecha de vencimiento y el sistema rechaza la carga según la capa 1 de RN-5.

3. **Filtros automáticos de higiene documental (anti-archivos vacíos):** sin reemplazar la validación legal humana, el sistema rechaza de inmediato archivos técnicamente inválidos antes de guardarlos (capa 1 de RN-5).

4. **Semáforo de riesgo temprano y recordatorios:**
   - **Al proveedor:** recordatorios automáticos escalonados (72 h, 24 h y 6 h antes de `cierre_recepcion`) mientras su expediente siga en `EN_CARGA`.
   - **Al `GESTOR`:** alerta preventiva en su panel si faltan 48 horas para `cierre_recepcion` y un proveedor que aceptó la invitación mantiene un avance bajo (ej. 0 % o menos del 50 % cargado), permitiéndole reaccionar antes de que venza el plazo.

5. **Declaración de responsabilidad (Firma Electrónica Simple) y doble nivel de "Día Cero":**
   - Al hacer clic en **"Enviar postulación"**, el proveedor debe confirmar una declaración explícita de responsabilidad autenticada (Firma Electrónica Simple nativa), confirmando que los documentos corresponden a lo solicitado y están vigentes. Esto queda registrado de forma inmutable en la bitácora vinculado a las huellas de integridad de los archivos enviados.
   - El cumplimiento tiene dos niveles estrictos sin excepciones (`ENVIADA` y `HABILITADA`), definidos en el punto 6 de RN-1.

#### RN-5 — Gestión documental

La estructura de requisito, documento y versión está en [DB_Diagram.md](DB_Diagram.md), sección 3.

##### Principios

1. **Integridad de origen:** Únicamente el `PROVEEDOR` puede subir archivos a su expediente. Ningún usuario interno (`ADMIN`, `GESTOR`, `REVISOR` ni `AUDITOR`) puede cargar ni reemplazar documentos en nombre de un oferente.
2. **Inmutabilidad absoluta de versiones:** Cada carga crea una nueva versión (`v1`, `v2`, `v3`...). Las versiones anteriores **nunca se sobrescriben ni se eliminan**, preservando el respaldo histórico completo ante auditorías o disputas.
3. **Validación en dos capas:** La plataforma automatiza la **higiene técnica y el control de vigencias** al momento de subir, pero la **validez legal y de contenido** la confirma siempre un `REVISOR` humano.
4. **Cadena de custodia completa:** Cada carga, declaración, visualización, descarga, revisión o vencimiento genera evidencia inmutable en la bitácora de auditoría.

##### Capa 1: Filtros automáticos de higiene técnica (al momento de subir)

Antes de aceptar un archivo en la bóveda, el sistema ejecuta validaciones automáticas y rechaza la carga de inmediato si incumple cualquiera de estas reglas:

- **Peso mínimo y máximo:** rechaza archivos vacíos (`0 bytes`), por debajo del umbral mínimo razonable (`< 5 KB`) o que superen el límite máximo permitido (`20 MB`).
- **Formato real e integridad:** verifica que el archivo corresponda realmente a un formato permitido (no un archivo vacío o de texto renombrado a `.pdf`), que no esté corrupto y que **no esté protegido con contraseña**.
- **Estructura mínima:** en archivos PDF, verifica que contenga al menos 1 página válida.
- **Bloqueo de duplicados exactos:** impide subir exactamente el mismo archivo (misma huella de integridad) en dos o más requisitos distintos dentro de la misma postulación.
- **Vigencia declarada:** si el requisito exige fecha de vigencia, el proveedor debe declararla obligatoriamente al subir. El sistema rechaza la carga si la fecha ya expiró o si vence antes de la fecha mínima exigida por el requisito.

##### Capa 2: Validación humana (etapa de evaluación o revisión temprana)

El `REVISOR` asignado (o un responsable interno habilitado) verifica manualmente:

- Que el documento corresponda al RUT del oferente y al requisito solicitado.
- Que la **fecha de vigencia declarada** por el proveedor coincida con la fecha impresa en el archivo (si discrepa, se marca `OBSERVADO` o `RECHAZADO`).
- Que cuente con las firmas externas, timbres o códigos de verificación exigidos cuando el requisito así lo indique.

##### Firmas y declaraciones

El sistema distingue tres escenarios de firma conforme a la operación real de licitaciones privadas:

| Escenario | Tratamiento en TenderSecure |
| --- | --- |
| **Documentos con firma externa** _(certificados oficiales, escrituras, boletas de garantía, anexos con FEA/notaría)_ | El proveedor sube el archivo ya firmado externamente. El `REVISOR` valida manualmente su autenticidad. El sistema puede mostrar una etiqueta informativa si detecta firma digital embebida, pero **nunca** aprueba el documento de forma automática. |
| **Firma Electrónica Simple (FES) / Aceptación trazable nativa** _(aceptación de bases, declaración de responsabilidad al enviar la postulación)_ | Se realiza mediante confirmación autenticada dentro de la plataforma. El sistema registra de forma inmutable la identidad del usuario, RUT de la empresa, correo, fecha/hora exacta, origen de sesión y la huella de integridad de los documentos incluidos en la declaración. |
| **Firma Electrónica Avanzada (FEA) nativa** | **Fuera de alcance.** La plataforma no emite ni gestiona certificados de FEA propios; si un requisito exige FEA, se maneja como documento con firma externa. |

##### Estados de un documento

```text
PENDIENTE ──► CARGADO ──┬──► APROBADO ──► (expira antes de adjudicar) ──► VENCIDO
                ▲       ├──► OBSERVADO ──► (proveedor sube v2) ──► CARGADO
                │       ├──► RECHAZADO (definitivo)
                │       └──► VENCIDO (expira antes de revisión)
                │                                                      │
                └────────────── (proveedor sube renovación v2) ◄───────┘
```

| Estado | Significado | Reglas y transiciones permitidas |
| --- | --- | --- |
| **`PENDIENTE`** | Requisito sin archivo cargado. | El `PROVEEDOR` sube `v1` y pasa a `CARGADO`. Si es obligatorio ("Día Cero"), bloquea el envío de la postulación. |
| **`CARGADO`** | Archivo recibido (superó filtros técnicos y vigencia), esperando revisión humana. | Mientras la postulación esté en `EN_CARGA`, el proveedor puede reemplazarlo subiendo una nueva versión (`v2`). Una vez enviada la postulación, queda congelado para evaluación. |
| **`OBSERVADO`** | El `REVISOR` detectó un problema **subsanable** (ej. página faltante, archivo borroso, fecha declarada incorrecta) y dejó comentario obligatorio. | Vuelve a bloquear la habilitación ("Día Cero"). Habilita al `PROVEEDOR` a subir una nueva versión dentro del plazo de subsanación, pasando nuevamente a `CARGADO`. |
| **`APROBADO`** | Validado por el `REVISOR` asignado (o por un responsable habilitado si no tenía revisor específico). | Queda **inmutable** (no admite nuevas versiones del proveedor). Solo puede salir de este estado automáticamente si expira su vigencia (`VENCIDO`). |
| **`RECHAZADO`** | Invalidado de forma **definitiva** por el `REVISOR` con motivo obligatorio (ej. documento adulterado o perteneciente a otra empresa). | **No permite subsanación** ni nuevas versiones. Si el requisito es obligatorio, impide habilitar la postulación y deriva en `DESCALIFICADA`. |
| **`VENCIDO`** | Estado automático por reloj cuando un documento `CARGADO` o `APROBADO` supera su fecha de vigencia antes de la adjudicación. | Bloquea inmediatamente la habilitación/adjudicación, alerta al `PROVEEDOR` y al `GESTOR`, y habilita la carga de una versión renovada si el proceso sigue abierto o en plazo de subsanación. |

##### Subsanación y vencimientos

1. **Subsanación acotada:** Un proveedor solo puede subir nuevas versiones tras el envío inicial cuando el documento está en estado `OBSERVADO` o `VENCIDO`, y únicamente mientras la licitación siga `ABIERTA` (si hubo revisión temprana) o dentro del plazo de evaluación/subsanación.
2. **Historial de revisiones por versión:** Si `v1` fue `OBSERVADO` y el proveedor sube `v2`, el revisor evalúa `v2` manteniendo visible el historial de `v1` y el comentario previo para confirmar que se corrigió el reparo.
3. **Vencimiento previo a la adjudicación:** Si un documento obligatorio pasa a `VENCIDO` mientras la postulación estaba `HABILITADA`, la postulación pierde automáticamente el estado `HABILITADA` (vuelve a `CON_OBSERVACIONES`) hasta que se cargue y apruebe una versión vigente.

#### RN-6 — Eventos obligatorios de auditoría

Cada evento se registra automáticamente en la bitácora con usuario, rol, cargo informativo (si aplica), motivo (cuando corresponda) y marca de tiempo. Detalla el requerimiento RF-10.

##### Plataforma

- Alta, suspensión o reactivación de organizaciones y provisión del primer `ADMIN` (con motivo).

##### Licitación

- Creación y publicación (`BORRADOR` -> `ABIERTA`) de la licitación.
- Prórroga de plazos o modificación de requisitos/responsables estando `ABIERTA` (con justificación obligatoria).
- Envío y publicación de consultas y respuestas (si la etapa está activa).
- Paso automático a `EN_EVALUACION`, expiración automática de invitaciones `PENDIENTE` y marcado de postulaciones `FUERA_DE_PLAZO`.
- Cambios de estado de cada postulación (`HABILITADA`, `CON_OBSERVACIONES`, `DESCALIFICADA` con motivo si fue manual).
- Cierre definitivo (`ADJUDICADA` indicando ganador único, `DESIERTA` con motivo, o `CANCELADA` con motivo).

##### Invitación y postulación

- Envío de invitación (RUT, correo, fecha de expiración).
- Revocación manual de invitación `PENDIENTE` (con motivo).
- Expiración automática de invitación (`EXPIRADA`).
- Aceptación (`ACEPTADA`) o declinación (`DECLINADA`, con motivo opcional) por parte del proveedor.
- Carga de cada versión de documento y declaración de vigencia.
- Envío formal de postulación (`ENVIADA`) con declaración de responsabilidad y huellas de integridad.
- Cierre automático por reloj como `FUERA_DE_PLAZO`.

##### Documentos (cadena de custodia)

- **Evidencia de carga:** usuario proveedor, RUT, versión generada, peso, fecha de vigencia declarada, huella de integridad del archivo y fecha/hora.
- **Evidencia de firma simple / declaración:** confirmación de envío y declaración de responsabilidad vinculada a las huellas de integridad de las versiones vigentes en ese instante.
- **Evidencia de acceso (confidencialidad):** cada visualización o descarga de una versión por parte de un `GESTOR`, `REVISOR` o `AUDITOR`, registrando quién accedió, su rol, su cargo y cuándo.
- **Evidencia de decisión y vencimiento:** cada veredicto (`OBSERVADO`, `APROBADO`, `RECHAZADO`) con usuario, rol, cargo, versión evaluada y comentario, así como todo paso automático a `VENCIDO`.

### Historias de usuario

#### `PLATFORM_ADMIN`

- **HU-00 (Alta y gobierno de organizaciones):** Como `PLATFORM_ADMIN`, quiero registrar una nueva organización mandante (con su RUT y razón social), provisionar su primer `ADMIN` y suspender o reactivar su cuenta si corresponde, sin acceder a sus licitaciones ni documentos, para operar el SaaS garantizando confidencialidad y neutralidad.
  - _Criterio de aceptación:_ Al crear una organización se habilita su primer `ADMIN`; si una organización es suspendida, sus trabajadores no pueden operar licitaciones activas; las rutas de licitaciones, postulaciones y bóveda documental siempre deniegan acceso a `PLATFORM_ADMIN`.
  - _Requerimientos:_ RF-19.

#### `ADMIN`

- **HU-01 (Gestión de equipo y continuidad):** Como `ADMIN`, quiero invitar trabajadores de mi empresa, indicar su cargo informativo y asignarles un rol único (`ADMIN`, `GESTOR`, `REVISOR` o `AUDITOR`), para controlar quién puede administrar la cuenta, gestionar licitaciones, revisar o auditar.
  - _Criterio de aceptación:_ El trabajador recibe acceso a la organización con los permisos exactos de su rol; si se desactiva su cuenta, pierde el acceso de inmediato. El sistema impide desactivar o degradar al último `ADMIN` activo de la organización.
  - _Requerimientos:_ RF-20.

#### `GESTOR`

- **HU-02 (Configuración y publicación):** Como `GESTOR`, quiero crear una licitación con código/folio, alcance, tipo/rubro, cronograma, requisitos obligatorios de "Día Cero" y responsables internos (asignando opcionalmente un revisor específico por requisito), para asegurar que cada área valide lo que le corresponde.
  - _Criterio de aceptación:_ No se puede pasar de `BORRADOR` a `ABIERTA` sin folio único, título/alcance, tipo de licitación, al menos un responsable, al menos un requisito obligatorio de "Día Cero" y fechas cronológicamente coherentes. Asignar un revisor puntual a un requisito no le otorga permisos para editar la licitación.
  - _Requerimientos:_ RF-12, RF-21, RF-22.
- **HU-03 (Invitación de oferentes):** Como `GESTOR`, quiero invitar proveedores indicando su RUT, correo y plazo de expiración en una licitación `ABIERTA`, para que acepten formalmente y carguen sus antecedentes en un expediente centralizado.
  - _Criterio de aceptación:_ Se crea una invitación en estado `PENDIENTE` con vista previa de requisitos; recién cuando el proveedor hace clic en aceptar se genera su postulación en estado `EN_CARGA`.
  - _Requerimientos:_ RF-27, RF-28.

#### `PROVEEDOR`

- **HU-04 (Carga, envío y subsanación documental):** Como `PROVEEDOR`, quiero ver en un solo panel mis invitaciones y licitaciones activas, subir los documentos requeridos con su fecha de vigencia, enviar mi postulación completa y subir nuevas versiones si algún archivo es `OBSERVADO` o pasa a `VENCIDO`, para cumplir con el "Día Cero" antes del cierre.
  - _Criterio de aceptación:_ El sistema muestra el porcentaje de cumplimiento, bloquea el envío mientras falte algún documento obligatorio o válido, exige declaración de responsabilidad al enviar y conserva el historial de versiones previas al resubir un archivo.
  - _Requerimientos:_ RF-18, RF-29, RF-30.

#### `REVISOR`

- **HU-05 (Revisión y trazabilidad):** Como `REVISOR`, quiero acceder a los expedientes de las licitaciones o requisitos donde fui asignado, visualizar o descargar los documentos y aprobarlos, o bien observarlos o rechazarlos con comentario obligatorio, para dejar respaldo auditable de mi validación humana.
  - _Criterio de aceptación:_ Solo puedo revisar documentos donde soy el revisor asignado (o requisitos sin revisor específico dentro de las licitaciones donde figuro como responsable); cada veredicto queda registrado sobre la versión evaluada y en la bitácora de auditoría con mi usuario, rol, cargo y marca de tiempo.
  - _Requerimientos:_ RF-13, RF-22.

#### `AUDITOR`

- **HU-06 (Fiscalización sin riesgo de alteración):** Como `AUDITOR`, quiero consultar cualquier licitación de mi organización, ver qué documentos se aprobaron y revisar la bitácora completa de acciones, sin poder modificar ningún estado, para respaldar decisiones ante el directorio.
  - _Criterio de aceptación:_ Todas las vistas se presentan en modo solo lectura y el sistema impide cualquier acción de creación, edición, invitación, carga o aprobación.
  - _Requerimientos:_ RF-04, RF-10.

## 8. Requerimientos no funcionales

| ID | Categoría | Requerimiento verificable | Métrica / criterio |
| --- | --- | --- | --- |
| RNF01 | Seguridad | `[Ej: sesiones seguras, cifrado, hash, RBAC]` | `[Cómo se valida]` |
| RNF02 | Performance | `[Ej: tiempo máximo de respuesta]` | `[p95 < X ms]` |
| RNF03 | Disponibilidad | `[Ej: tolerancia a reinicios]` | `[Criterio]` |
| RNF04 | Accesibilidad | `[Ej: WCAG 2.2 AA]` | `[Checklist / auditoría]` |
| RNF05 | Auditoría | `[Ej: acciones sensibles auditadas]` | `[Eventos mínimos]` |

## 9. Priorización del MVP

### Incluido en MVP

- `Creación e importación de licitaciones con requisitos y fechas límite (RF-11, RF-12).`
- `Bóveda documental y plantillas de requisitos por tipo de documento (RF-15).`
- `Revisión y aprobación/rechazo manual por el mandante, con control "Día Cero" (RF-13).`
- `Alertas de vencimiento y plazos (RF-16 a RF-18).`
- `Registro de auditoría inalterable (RF-10).`
- `Portal de proveedores para subir documentos (MVP, pendiente: no está en el prototipo).`

### Diferido

- `Gestor de plantillas de requisitos por tipo de licitación (en el MVP solo hay plantillas simples de prueba) [E-03].`
- `Reportes exportables para directorio.`
- `Envío de recordatorios desde el dominio propio del cliente, para evitar filtros antiphishing [E-03].`
- `Seguimiento anual de proveedores fuera de licitaciones puntuales [E-03] [H].`

### Descartado

- `Scraping de portales públicos (SII, Mercado Público) [E-01].`
- `Validación automática de autenticidad sin revisión humana [E-04].`
- `Firma Electrónica Avanzada (FEA) nativa.`

## 10. Métricas de éxito

| Métrica | Línea base | Meta | Cómo se mide |
| --- | --- | --- | --- |
| `[Métrica 1]` | `[Actual]` | `[Meta]` | `[Fuente]` |
| `[Métrica 2]` | `[Actual]` | `[Meta]` | `[Fuente]` |

## 11. Riesgos y decisiones

| Riesgo / decisión | Impacto | Mitigación / resolución | Estado |
| --- | --- | --- | --- |
| `[Riesgo 1]` | `Bajo / Medio / Alto` | `[Plan]` | `Abierto` |
| Alta de organizaciones: aquí es exclusiva de `PLATFORM_ADMIN`, pero el [ADR-003](../Adr/003-integracion-zitadel.md) propone registro público de empresas desde la landing. | Alto | Elegir una de las dos y ajustar RF-19 o el ADR. | `Abierto` |
| Vigencia: RN-5 usa la fecha de vencimiento que declara el proveedor; RF-16 a RF-18 la calculan con los días configurados por tipo de documento. | Alto | Definir cuál manda y cómo se combinan. | `Abierto` |
| Paso a `HABILITADA`: RF-13 pide que una persona lo confirme; las reglas solo fijan la condición (100 % aprobado y vigente). | Medio | Definir si es automático o confirmado. | `Abierto` |
| Permisos de la Biblioteca documental (RF-08, RF-14 a RF-18): la matriz de la sección 5 no los cubre. | Medio | Definir qué roles la ven y la editan. | `Abierto` |
| Importación desde Excel (RF-11): sus columnas de etapa y estado son anteriores a las 6 etapas y los macro-estados de RN-2. | Medio | Ajustar la plantilla y definir en qué estado quedan las licitaciones importadas. | `Abierto` |

## 12. Dependencias

- `[Dependencia técnica]`
- `[Dependencia de negocio]`
- `[Dependencia externa]`

## 13. Checklist de completitud

- [ ] El problema está claramente definido.
- [ ] Los usuarios objetivo están identificados.
- [ ] El MVP está separado de fases futuras.
- [ ] Cada RF tiene criterio de aceptación verificable.
- [ ] Cada RNF tiene forma de medición.
- [ ] Las decisiones relevantes están registradas.
- [ ] Los riesgos principales tienen mitigación.
