# Ciclo de Vida de una Licitación Privada — TenderSecure

> Documento funcional de reglas de negocio. Define la clasificación, datos mínimos de configuración, etapas, hitos, macro-estados de la licitación, micro-estados de las postulaciones y reglas de control del proceso desde su creación hasta su cierre definitivo.

---

## 1. Principios del proceso

1. **Enfoque exclusivo en licitaciones privadas:** El proceso es por invitación directa del mandante; no existe publicación abierta ni postulación espontánea de terceros.
2. **Separación de dimensiones:** El sistema distingue tres niveles independientes de avance:
   - **Etapas del cronograma (Hitos):** calendario temporal del proceso.
   - **Macro-estado de la licitación:** estado global que define qué acciones están permitidas o bloqueadas.
   - **Micro-estado de cada postulación:** avance individual de cada proveedor invitado.
3. **Adjudicación única sin excepciones:** Una licitación privada finalizada con éxito se adjudica a **un único proveedor ganador**, cuya postulación debe encontrarse en estado `HABILITADA` (100 % de requisitos obligatorios aprobados y vigentes). Ningún rol puede saltarse esta regla.
4. **Igualdad de condiciones y confidencialidad:** Ningún proveedor conoce quiénes son los demás oferentes ni el estado de sus expedientes. Toda aclaración, prórroga o modificación de reglas durante el proceso se comunica a todos los participantes aceptados por igual.

---

## 2. Clasificación y datos mínimos de identificación

### Clasificación en dos niveles

Para organizar el historial, facilitar filtros en el panel y estructurar requisitos según el tipo de contrato, cada licitación se clasifica en dos niveles:

1. **Tipo de licitación (lista fija — obligatorio):** define la naturaleza del contrato.
   - `SERVICIOS` (mantención, aseo, seguridad, TI, consultoría)
   - `OBRAS` (construcción, remodelación, infraestructura)
   - `SUMINISTRO` (compra de bienes, insumos, equipamiento)
   - `ARRIENDO` (maquinaria, flota, espacios)
   - `OTRO`
2. **Categoría / Rubro (opcional y configurable por organización):** etiqueta libre o catálogo propio de cada empresa mandante (ej. _"Logística"_, _"TI y Software"_, _"Obras Civiles"_, _"Mantención"_) para agrupar procesos según su industria.

### Requisitos mínimos para publicar (`BORRADOR` -> `ABIERTA`)

Una licitación no puede pasar de `BORRADOR` a `ABIERTA` mientras no cuente con:

- **Código / Folio único dentro de la organización** (ej. `LIC-2026-001`, autogenerado o editable).
- **Título** y **descripción del alcance**.
- **Tipo de licitación** seleccionado.
- **Al menos 1 responsable interno** asignado.
- **Al menos 1 requisito documental obligatorio ("Día Cero")** configurado.
- **Cronograma válido** con fechas cronológicamente coherentes.

---

## 3. Etapas del cronograma e hitos

Toda licitación privada se estructura en **6 etapas secuenciales**. La etapa de _Consultas y aclaraciones_ es opcional y el `GESTOR` asignado (o `ADMIN`) decide si activarla al configurar el proceso.

| #     | Etapa                                     | Qué ocurre en la práctica                                                                                                                                                                                                               | Hito de cierre (Compuerta)                                                                                                                                        |
| :---- | :---------------------------------------- | :-------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | :---------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| **0** | **Preparación interna**                   | El `GESTOR` asignado (o `ADMIN`) configura folio, alcance, tipo/rubro, cronograma, lista de requisitos documentales ("Día Cero" y complementarios) y asigna a los responsables y revisores internos.                                    | **Publicación / Apertura:** la licitación pasa a `ABIERTA` y se habilita el envío de invitaciones.                                                                |
| **1** | **Convocatoria e invitaciones**           | Se invitan proveedores por RUT y correo. Cada oferente revisa la vista previa de requisitos y decide si acepta o declina participar (detalle en `Invitacion_Proveedores.md`).                                                           | **Vencimiento de invitaciones:** caducan las invitaciones sin respuesta (`EXPIRADA`).                                                                             |
| **2** | **Consultas y aclaraciones** _(opcional)_ | Los proveedores que aceptaron la invitación envían preguntas sobre bases o requisitos. El `GESTOR` asignado (o `ADMIN`) responde y publica las aclaraciones para todos los participantes aceptados, manteniendo anónimo quién preguntó. | **Cierre de consultas:** se bloquean nuevas preguntas para estabilizar las reglas del proceso.                                                                    |
| **3** | **Recepción documental ("Día Cero")**     | Los proveedores aceptados cargan sus documentos (sujetos a filtros de higiene técnica y vigencia) y envían formalmente su postulación completa con declaración de responsabilidad.                                                      | **Cierre de recepción (`cierre_recepcion`):** se cierra la ventana de carga inicial; quien no envió el 100 % obligatorio pasa automáticamente a `FUERA_DE_PLAZO`. |
| **4** | **Evaluación y subsanación**              | Cada `REVISOR` asignado (o responsable habilitado) valida los documentos correspondientes. Si detecta un reparo corregible, marca el archivo como `OBSERVADO` y habilita la carga de una nueva versión dentro del plazo permitido.      | **Cierre de evaluación (`cierre_evaluacion`):** queda definido qué postulaciones cumplen el 100 % (`HABILITADA`) y cuáles quedan en `DESCALIFICADA`.              |
| **5** | **Adjudicación y cierre**                 | Con las postulaciones habilitadas, el `GESTOR` asignado (o `ADMIN`) selecciona al único proveedor ganador, registra la resolución y el sistema notifica el resultado a los participantes.                                               | **Cierre definitivo:** la licitación pasa a solo lectura permanente y queda sellada para auditoría.                                                               |

_Nota sobre revisión temprana:_ El `GESTOR` asignado (o `ADMIN`) puede habilitar opcionalmente la **revisión temprana**, permitiendo que los revisores comiencen a evaluar postulaciones que **ya pasaron a estado `ENVIADA`** durante `ABIERTA` (nunca mientras siguen en `EN_CARGA`), sin alterar la compuerta automática de `cierre_recepcion`.

---

## 4. Macro-estados de la licitación

Los macro-estados gobiernan el comportamiento global del proceso:

- **Flujo principal:** `BORRADOR` -> `ABIERTA` -> `EN_EVALUACION` -> `ADJUDICADA` o `DESIERTA`
- **Cierre anticipado:** desde `BORRADOR`, `ABIERTA` o `EN_EVALUACION` se puede pasar a `CANCELADA`

| Estado              | Significado operativo                                                                                                 | Reglas de operación                                                                                                                                                                                                                                                                                                     |
| :------------------ | :-------------------------------------------------------------------------------------------------------------------- | :---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| **`BORRADOR`**      | En configuración interna. Invisible para proveedores.                                                                 | El `GESTOR` asignado o `ADMIN` edita libremente folio, requisitos, fechas, tipo/rubro y responsables. No se pueden enviar invitaciones todavía.                                                                                                                                                                         |
| **`ABIERTA`**       | Proceso activo (cubre convocatoria, consultas opcionales y recepción).                                                | Se envían invitaciones, se atienden consultas y los oferentes cargan sus expedientes. **Modificaciones en curso:** si el `GESTOR` asignado o `ADMIN` cambia una fecha o requisito estando `ABIERTA`, el sistema exige justificación obligatoria, lo registra en auditoría y notifica a todos los proveedores aceptados. |
| **`EN_EVALUACION`** | Venció `cierre_recepcion`; comienza la revisión formal.                                                               | Se bloquean nuevas invitaciones y envíos iniciales. Los revisores aprueban, observan o rechazan documentos. Solo se permite subir nuevas versiones a proveedores con documentos `OBSERVADO`s o `VENCIDO`s dentro del plazo de subsanación.                                                                              |
| **`ADJUDICADA`**    | Proceso finalizado con **un único proveedor ganador**.                                                                | **Solo lectura total** para todos los roles. Solo se permite consultar, descargar documentos y revisar la bitácora de auditoría.                                                                                                                                                                                        |
| **`DESIERTA`**      | Proceso finalizado **sin ganador** (ej. ningún oferente llegó a `HABILITADA` o ninguna oferta cumplió los criterios). | **Solo lectura total.** Exige motivo registrado en auditoría para respaldar decisiones internas o abrir un nuevo proceso.                                                                                                                                                                                               |
| **`CANCELADA`**     | Proceso detenido anticipadamente por decisión del mandante antes de adjudicar (ej. cambio de presupuesto o alcance).  | **Solo lectura total.** Exige motivo obligatorio del `GESTOR` asignado o `ADMIN` y notifica automáticamente a los proveedores activos.                                                                                                                                                                                  |

---

## 5. Micro-estados de la postulación (Expediente del proveedor)

Cada postulación nace únicamente cuando el proveedor **acepta** su invitación (`ACEPTADA`) y evoluciona de forma independiente a la de los demás oferentes:

| Estado                  | Significado                                                                                                                                                                                                              | Transiciones y efectos                                                                                                                                                                              |
| :---------------------- | :----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | :-------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| **`EN_CARGA`**          | El proveedor aceptó la invitación y está subiendo o reemplazando archivos en borrador.                                                                                                                                   | No puede enviar su postulación mientras falte algún documento obligatorio de "Día Cero" válido y vigente.                                                                                           |
| **`ENVIADA`**           | El proveedor cargó el 100 % obligatorio y confirmó el envío formal (con declaración de responsabilidad) antes de `cierre_recepcion`.                                                                                     | Pasa a bandeja de evaluación al iniciar `EN_EVALUACION` (o de inmediato si está activa la revisión temprana).                                                                                       |
| **`FUERA_DE_PLAZO`**    | Llegó la fecha exacta de `cierre_recepcion` y la postulación seguía en `EN_CARGA`.                                                                                                                                       | Se bloquea automáticamente. No entra a evaluación de los revisores.                                                                                                                                 |
| **`EN_REVISION`**       | Los responsables internos están validando los documentos del expediente.                                                                                                                                                 | Puede derivar en `CON_OBSERVACIONES`, `HABILITADA` o `DESCALIFICADA`.                                                                                                                               |
| **`CON_OBSERVACIONES`** | Al menos un documento obligatorio fue marcado `OBSERVADO` por un revisor o pasó automáticamente a `VENCIDO`.                                                                                                             | Habilita al proveedor a subir una nueva versión del archivo afectado mientras la licitación siga `ABIERTA` (si hubo revisión temprana) o dentro del plazo de evaluación/subsanación.                |
| **`HABILITADA`**        | **100 % de los requisitos obligatorios están `APROBADO`s y vigentes.**                                                                                                                                                   | Único estado que permite seleccionar al proveedor como ganador. Si un documento obligatorio pasa a `VENCIDO` antes de adjudicar, pierde automáticamente este estado y vuelve a `CON_OBSERVACIONES`. |
| **`DESCALIFICADA`**     | Tiene al menos un documento obligatorio `RECHAZADO` (definitivo), no subsanó a tiempo antes de `cierre_evaluacion`, o fue retirada/descalificada por el `GESTOR` asignado o `ADMIN` con motivo obligatorio en auditoría. | Queda fuera de la adjudicación de forma definitiva.                                                                                                                                                 |
| **`ADJUDICADA`**        | Postulación seleccionada como ganadora única de la licitación.                                                                                                                                                           | Estado final inmutable tras el cierre.                                                                                                                                                              |
| **`NO_ADJUDICADA`**     | Postulación que participó pero no resultó seleccionada como ganadora.                                                                                                                                                    | Estado final inmutable tras el cierre.                                                                                                                                                              |

---

## 6. Resumen del comportamiento documental

_(El detalle completo de bóveda, versionado inmutable, vigencias, firmas, filtros técnicos y revisión se define en `Gestion_Documental.md`)._

Dentro de cada postulación, cada requisito exigido mantiene un estado documental propio:

- **`PENDIENTE`:** requisito aún sin archivo cargado.
- **`CARGADO`:** archivo subido que superó los filtros técnicos automáticos y validación de vigencia, esperando revisión humana.
- **`OBSERVADO`:** el revisor detectó un problema corregible y dejó comentario obligatorio; habilita al proveedor a subir una nueva versión sin sobrescribir la anterior.
- **`APROBADO`:** validado por el revisor asignado (o por un responsable habilitado de la licitación si no tiene revisor específico). Queda inmutable mientras siga vigente.
- **`RECHAZADO`:** invalidado definitivamente por el revisor con motivo obligatorio; no admite subsanación e impide la habilitación del expediente si es obligatorio.
- **`VENCIDO`:** estado automático por reloj cuando un documento `CARGADO` o `APROBADO` supera su fecha de vigencia antes de la adjudicación; bloquea la habilitación hasta subir y aprobar una versión renovada si el plazo lo permite.

---

## 7. Reglas automáticas de protección al mandante

1. **Cronología coherente:** El sistema impide guardar o publicar una licitación con fechas invertidas. Debe cumplirse estrictamente: `apertura < cierre_consultas (si aplica) < cierre_recepcion < cierre_evaluacion <= fecha_estimada_adjudicacion`.
2. **Prórroga de plazos:** Una fecha límite solo puede **extenderse hacia adelante** mientras la etapa siga activa. Si ya existen proveedores aceptados, **nunca** puede acortarse un plazo. Toda prórroga exige justificación obligatoria en auditoría y notifica automáticamente a todos los proveedores aceptados.
3. **Cierre automático por reloj:** Al cumplirse la fecha y hora exacta de `cierre_recepcion`, el sistema pasa la licitación a `EN_EVALUACION` sin depender de acción manual del `GESTOR`, marca como `EXPIRADA` toda invitación que siga `PENDIENTE` y marca como `FUERA_DE_PLAZO` a toda postulación que siga en `EN_CARGA`.
4. **Cierre de subsanación:** Si llega la fecha de `cierre_evaluacion` y una postulación sigue en `CON_OBSERVACIONES` sin haber subsanado y obtenido aprobación en todos sus requisitos obligatorios, queda impedida de pasar a `HABILITADA` y deriva en `DESCALIFICADA`.
5. **Candado de adjudicación única:** El sistema solo permite pasar una licitación a `ADJUDICADA` seleccionando **exactamente 1 postulación** que se encuentre en estado `HABILITADA`. Si ninguna postulación está `HABILITADA`, la licitación solo puede cerrarse como `DESIERTA` o `CANCELADA`.
6. **Notificación automática de cierre:** Al pasar a `ADJUDICADA`, `DESIERTA` o `CANCELADA`, el sistema notifica el resultado a todos los proveedores que aceptaron participar y bloquea cualquier edición posterior.

---

## 8. Eventos obligatorios de auditoría

Toda transición relevante del ciclo de vida debe quedar registrada automáticamente en la bitácora con usuario, rol, cargo informativo (si aplica), motivo (cuando corresponda) y marca de tiempo:

- Creación y publicación (`BORRADOR` -> `ABIERTA`) de la licitación.
- Prórroga de plazos o modificación de requisitos/responsables estando `ABIERTA` (con justificación obligatoria).
- Envío y publicación de consultas y respuestas (si la etapa está activa).
- Paso automático a `EN_EVALUACION`, expiración automática de invitaciones `PENDIENTE` y marcado de postulaciones `FUERA_DE_PLAZO`.
- Cambios de estado de cada postulación (`HABILITADA`, `CON_OBSERVACIONES`, `DESCALIFICADA` con motivo si fue manual).
- Cierre definitivo (`ADJUDICADA` indicando ganador único, `DESIERTA` con motivo, o `CANCELADA` con motivo).
