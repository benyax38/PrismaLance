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
- `Firma electrónica dentro de la plataforma: una plantilla puede exigir que el proveedor entregue un documento ya firmado ("firma requerida"), pero TenderSecure no firma documentos.`
- `Validación automática de autenticidad: la revisión de documentos falsificados la hace siempre una persona [E-04].`
- `Gestión financiera o transaccional de la licitación (ofertas económicas, pagos).`

## 5. Usuarios objetivo

| Usuario / actor | Necesidad | Nivel de acceso | Frecuencia de uso |
| --- | --- | --- | --- |
| `Administrador del mandante (responsable de licitaciones o proveedores)` | `Configurar licitaciones y requisitos, revisar y aprobar documentos, recibir alertas [E-03, E-04]` | `ADMIN` | `Diaria` |
| `Usuario de solo lectura (gerente, auditor, área jurídica)` | `Consultar expedientes y el registro de auditoría como evidencia ante directorio o fiscalizadores [E-01, E-02]` | `LECTURA` | `Semanal` |
| `Proveedor / oferente` | `Ver los requisitos y plazos y subir sus documentos en el portal de proveedores [E-03]` | `PROVEEDOR` (solo su expediente) | `Por licitación` |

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
| Requisitos regulatorios | `Ley de Protección de Datos Personales, estándares de auditoría ISO 27001 (la firma electrónica, Ley 19.799, queda fuera de alcance: ver No objetivos)` |

## 7. Alcance funcional

> Esta sección se completó a partir de `Prototipo/Plataforma_Licitaciones_funcionalidades_y_prompt.md`, que describe las funcionalidades ya construidas en el prototipo `Prototipo/TenderSecure.html` (rol mandante: la empresa que convoca licitaciones y revisa/valida la documentación de sus proveedores).
>
> **Portal de proveedores:** es parte del MVP (el proveedor ve requisitos y plazos y sube sus documentos), pero **no está construido en el prototipo actual**: el prototipo solo tiene las pantallas del mandante, y el portal aparece únicamente como destino de los correos y recordatorios.

### Módulos del producto

| Módulo | Propósito | Actor principal | Prioridad |
| --- | --- | --- | --- |
| `Acceso y cuenta` | `Autenticación, recuperación de contraseña y aceptación de invitación de usuarios del mandante.` | `Administrador / Solo lectura` | `MVP` |
| `Licitaciones` | `Crear, importar, listar y filtrar licitaciones, con indicadores de avance y alertas.` | `Administrador` | `MVP` |
| `Expediente y solicitudes de proveedor` | `Revisar, aprobar/rechazar documentos de proveedores y validar proveedores por licitación.` | `Administrador` | `MVP` |
| `Biblioteca documental` | `Mantener tipos de documento, sus plantillas, vigencias/reglas normativas, documentos tipo del mandante y vencimientos.` | `Administrador` | `MVP` |
| `Auditoría` | `Registrar y consultar todos los eventos del sistema de forma inalterable.` | `Administrador / Solo lectura (auditor)` | `MVP` |

### Requerimientos funcionales

Usa IDs estables. No reutilices IDs eliminados.

> Los IDs RF-11 a RF-18 corresponden exactamente a los comentarios `(RF-xx)` presentes en el código del prototipo (`Prototipo/TenderSecure.html`). Los IDs RF-01 a RF-10 cubren el resto de las funcionalidades descritas en el documento de origen que no llevan una etiqueta explícita allí.

| ID | Módulo | Requerimiento | Prioridad | Estado |
| --- | --- | --- | --- | --- |
| RF-01 | Acceso y cuenta | El sistema debe permitir iniciar sesión con correo y contraseña, validando campos vacíos/formato inválido y mostrando estado de carga y error de credenciales. | Must | Implementado en prototipo |
| RF-02 | Acceso y cuenta | El sistema debe permitir recuperar la contraseña en 4 pasos (correo, aviso de envío, nueva contraseña con reglas visibles, confirmación). | Must | Implementado en prototipo |
| RF-03 | Acceso y cuenta | El sistema debe permitir aceptar una invitación (nombre, contraseña, términos) y configurar preferencias de notificación, ingresando luego con rol de solo lectura. | Must | Implementado en prototipo |
| RF-04 | Acceso y cuenta | El sistema debe distinguir un rol Administrador (aprueba, rechaza, valida y configura) de un rol Solo lectura (consulta y exporta, sin poder modificar), avisando permanentemente a este último. | Must | Implementado en prototipo |
| RF-05 | Licitaciones | El sistema debe listar las licitaciones con filtros por etapa, búsqueda por nombre/código/tipo, filtro por responsable, y alertas automáticas (proveedor válido con documento vencido, solicitudes por atender, licitación sin solicitudes). | Must | Implementado en prototipo |
| RF-06 | Expediente y solicitudes de proveedor | El sistema debe mostrar el expediente de una licitación con indicadores de avance y las pestañas Proveedores, Documentos exigidos, Hitos y Actividad. | Must | Implementado en prototipo |
| RF-07 | Expediente y solicitudes de proveedor | El sistema debe mostrar una cola de trabajo global con todas las solicitudes de todas las licitaciones, filtrable y ordenada por prioridad. | Must | Implementado en prototipo |
| RF-08 | Biblioteca documental | El sistema debe enmascarar los campos del mandante y el contenido de los documentos tipo, exigiendo reautenticación con la contraseña de sesión para verlos o editarlos, con bloqueo automático tras un tiempo configurable. | Must | Implementado en prototipo |
| RF-09 | Acceso y cuenta | El sistema debe notificar al usuario (documentos subidos para revisar, proveedores listos para validar, documentos vencidos o por vencer) y permitir marcarlas como leídas. | Must | Implementado en prototipo |
| RF-10 | Auditoría | El sistema debe registrar de forma inalterable (solo inserción) toda acción relevante (documentos, licitaciones, plantillas, configuración, firmas, sesiones, permisos), con fecha/hora, usuario, acción, objeto, licitación, IP y huella. | Must | Implementado en prototipo |
| RF-11 | Licitaciones | El sistema debe permitir importar licitaciones desde un archivo Excel/CSV usando una plantilla descargable, validando cada fila con una vista previa (KPIs y errores) y confirmando la importación solo de las licitaciones válidas. | Must | Implementado en prototipo |
| RF-12 | Licitaciones | El sistema debe permitir crear una nueva licitación con código automático, tipo, nombre, cierre de recepción (no anterior a hoy), responsable y un checklist de documentos exigidos por categoría. | Must | Implementado en prototipo |
| RF-13 | Expediente y solicitudes de proveedor | El sistema debe permitir gestionar las solicitudes de proveedores a una licitación y marcar a un proveedor como válido solo cuando todos sus documentos exigidos estén aprobados y vigentes, bloqueando la validación y listando lo faltante en caso contrario. | Must | Implementado en prototipo |
| RF-14 | Biblioteca documental | El sistema debe permitir mantener campos guardados del mandante y documentos tipo (textos con campos variables) para generar automáticamente, por licitación, los documentos exigidos a partir de esos campos y los datos de la licitación. | Must | Implementado en prototipo |
| RF-15 | Biblioteca documental | El sistema debe permitir configurar, por tipo de documento exigido, una plantilla con formato modelo descargable, formato aceptado, firma requerida, instrucciones para el proveedor y criterios de revisión editables. | Must | Implementado en prototipo |
| RF-16 | Biblioteca documental | El sistema debe permitir editar, por tipo de documento, la vigencia en días (vacío = no vence) y los días de aviso previos al vencimiento. | Must | Implementado en prototipo |
| RF-17 | Biblioteca documental | El sistema debe validar la vigencia y el aviso de cada tipo de documento contra reglas normativas (ley) o de política de compras de la empresa (máximo o mínimo de días), impidiendo guardar mientras existan errores. | Must | Implementado en prototipo |
| RF-18 | Biblioteca documental | El sistema debe identificar los documentos aprobados de proveedores que están vencidos o por vencer, generar un aviso automático según los días de aviso configurados y permitir solicitar la actualización al proveedor. | Must | Implementado en prototipo |

### Detalle por requerimiento

#### RF-11 — Importar licitaciones desde Excel

**Descripción:**
El sistema debe permitir importar licitaciones masivamente desde un archivo Excel/CSV (plantilla descargable con hoja de ejemplo e instrucciones), validando el archivo fila por fila antes de confirmar la importación.

**Actores:**
Administrador (primario).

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
Administrador (primario).

**Precondiciones:**

- El administrador tiene sesión iniciada con permisos de edición.

**Flujo principal:**

1. El administrador abre "Nueva licitación" y completa tipo, nombre, cierre de recepción y responsable (el código se genera automáticamente).
2. Selecciona los documentos exigidos al proveedor, a partir de una selección sugerida por tipo o a mano, marcando los propios del rubro.
3. Opcionalmente deja activa la generación de documentos tipo al crear.
4. El sistema guarda la licitación con su estado inicial.

**Flujos alternativos / errores:**

- Si el cierre de recepción ingresado es anterior a hoy, o no se selecciona ningún documento exigido, el sistema rechaza la creación.

**Criterios de aceptación BDD:**

- **Dado** datos válidos y al menos un documento exigido seleccionado, **cuando** el administrador confirma, **entonces** la licitación se crea y queda visible en el listado.
- **Dado** un cierre de recepción anterior a hoy, **cuando** el administrador intenta guardar, **entonces** el sistema rechaza la creación y muestra el error.

#### RF-13 — Gestión y validación de solicitudes de proveedor

**Descripción:**
El sistema debe permitir revisar los documentos de cada solicitud de proveedor y marcarlo como válido solo cuando todos los documentos exigidos estén aprobados y vigentes.

**Actores:**
Administrador (primario), Proveedor (secundario, mediante carga de documentos).

**Precondiciones:**

- Existe una licitación con al menos una solicitud de proveedor.

**Flujo principal:**

1. El administrador abre la solicitud de un proveedor y revisa cada documento exigido.
2. Aprueba (confirmando los criterios de revisión de la plantilla) o rechaza (indicando motivo) cada documento.
3. Cuando todos los documentos exigidos están aprobados y vigentes, el sistema habilita "Marcar como proveedor válido".
4. El administrador confirma la validación.

**Flujos alternativos / errores:**

- Si falta algún documento aprobado o vigente, el sistema bloquea la validación y muestra en un modal la lista de lo que falta.
- El administrador puede quitar la validación de un proveedor ya validado.

**Criterios de aceptación BDD:**

- **Dado** que todos los documentos exigidos de un proveedor están aprobados y vigentes, **cuando** el administrador confirma la validación, **entonces** el proveedor queda marcado como válido.
- **Dado** que falta al menos un documento aprobado o vigente, **cuando** el administrador intenta validar al proveedor, **entonces** el sistema bloquea la acción y lista los documentos faltantes.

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
- `Firma electrónica dentro de la plataforma.`

## 10. Métricas de éxito

| Métrica | Línea base | Meta | Cómo se mide |
| --- | --- | --- | --- |
| `[Métrica 1]` | `[Actual]` | `[Meta]` | `[Fuente]` |
| `[Métrica 2]` | `[Actual]` | `[Meta]` | `[Fuente]` |

## 11. Riesgos y decisiones

| Riesgo / decisión | Impacto | Mitigación / resolución | Estado |
| --- | --- | --- | --- |
| `[Riesgo 1]` | `Bajo / Medio / Alto` | `[Plan]` | `Abierto` |
| `[Decisión 1]` | `[Impacto]` | `[Motivo]` | `Aprobada` |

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
