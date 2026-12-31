# Métricas y tracción — Grupo N — Desafío: <nombre>

Este archivo va en `docs/metricas.md` del repositorio. Es la sección de tracción del informe de
la PEP 2 y el centro del componente **Tracción medida (25 %)**. Se entrega con todo lo demás el
**viernes 15 de enero de 2027, 23:59** (etiqueta `pep2`). Se trabajó en la clase 20 (métricas,
KPIs y tracción) sobre lo que definió la clase 15 (activación, retención, estrella del norte).

**Cómo se usa:** se actualiza **cada jueves, al cerrar el sprint** (sprint 2: 24 al 30 dic;
sprint 3: 31 dic al 6 ene; sprint 4: 7 al 13 ene). Los números salen de **consultas SQL
guardadas en `docs/consultas/`**, no de una planilla ni de memoria. Si una definición cambia, se
deja el cambio con su fecha en la sección final: el historial del repositorio lo muestra igual.

**Tres reglas de la rúbrica:**
- **Cuentas reales:** pymes (o el cliente de su proyecto) del segmento. Compañeros de curso,
  familia y amigos sirven para probar el producto, pero **no son tracción**: van aparte, en su
  propia fila.
- **Siempre con denominador:** «3 de 5», no «60 %». Con pocos casos, el porcentaje engaña.
- **Las cuentas que no volvieron aparecen**, con su razón. Esconderlas vuelve sospechoso todo lo
  demás. Tracción baja medida con honestidad es un resultado aprobado.

Códigos: `[P-NN]` para cada cuenta en piloto (una pyme), `[E-NN]` para las entrevistas de las
fases anteriores. Ningún dato personal en este archivo ni en la tabla de eventos.

## Definiciones

| Métrica | Definición operativa (qué evento, qué condición) | Consulta | Por qué esta y no otra |
|---|---|---|---|
| Activación | Ej.: la cuenta publicó su primera semana de turnos con la herramienta | `docs/consultas/activacion.sql` | |
| Retención | Ej.: la cuenta repitió la acción de valor en la semana siguiente a su activación | `docs/consultas/retencion.sql` | |
| Estrella del norte (la métrica de valor, medida) | Ej.: semanas de turnos publicadas por todas las cuentas activas, por semana | `docs/consultas/estrella.sql` | |
| Contramétrica (lo que no debe empeorar) | Ej.: semanas publicadas con algún trabajador sobre el límite legal | `docs/consultas/contrametrica.sql` | |

**Ventana de retención:** … días. Tiene que caber dentro del piloto: con pilotos de dos semanas,
una retención a 30 días no se puede medir.

**Activación asistida o espontánea:** se marca en la tabla de eventos (columna `asistido`). Se
reportan por separado: las dos valen, pero no significan lo mismo.

## Instrumentación

- Tabla `eventos` creada por la migración: `migraciones/…`
- Columnas: `id`, `tenant_id`, `tipo`, `ocurrido_en`, `asistido`, … (sin nombres, RUT, correos ni
  otros datos personales)
- Eventos que se registran (el camino al valor):

| Evento | Cuándo se registra | Desde qué fecha está en producción |
|---|---|---|
| | | |

## Embudo de cuentas

Números absolutos, del contacto al uso repetido. Una columna por cierre de sprint.

| Etapa | Al 30 dic | Al 6 ene | Al 13 ene | Fuente |
|---|---|---|---|---|
| Cuentas contactadas | | | | `bitacora-contactos.md` |
| Respondieron | | | | `bitacora-contactos.md` |
| Demo o reunión | | | | `bitacora-contactos.md` |
| Piloto iniciado (cuenta creada) | | | | consulta |
| Activadas (asistidas / espontáneas) | … / … | … / … | … / … | `activacion.sql` |
| Volvieron (retención) | | | | `retencion.sql` |
| Pagaron o se comprometieron a pagar | | | | registro del equipo |

**Lectura del embudo:** ¿dónde se pierden más cuentas, y qué dijeron las que se fueron?

## Vista por cuenta

Una fila por cuenta real. Las cuentas del entorno del equipo van en la tabla siguiente.

| Cuenta | Rubro y tamaño | Canal por el que llegó | Inicio del piloto | ¿Se activó? (asistida / espontánea) | ¿Volvió? | Qué pasó y por qué |
|---|---|---|---|---|---|---|
| [P-01] | | | | | | |
| [P-02] | | | | | | |

### Cuentas del entorno del equipo (no son tracción)

| Cuenta | Para qué se usó | Desde cuándo |
|---|---|---|
| | Pruebas del flujo, demo | |

## Retención y cohortes

Si hay más de una semana de datos, una fila por semana de activación (cohorte). Los valores son
cuentas, no porcentajes.

| Cohorte (semana de activación) | Cuentas activadas | Volvieron en la semana 1 | Volvieron en la semana 2 |
|---|---|---|---|
| | | | |

## Estrella del norte por semana

| Semana | Estrella del norte | Contramétrica | Comentario |
|---|---|---|---|
| 24 al 30 dic | | | |
| 31 dic al 6 ene | | | |
| 7 al 13 ene | | | |

**Meta con fecha:** al … , … (y la contramétrica no supera …). ¿Se cumplió? ¿Por qué?

## Supuestos frente a lo medido

La tabla de supuestos de `unit-economics.md`, comparada con lo que el piloto midió. Donde no hay
dato todavía, se escribe «sin dato aún»: es una respuesta válida.

| Supuesto de `unit-economics.md` | Valor supuesto | Lo medido | Fuente del dato | ¿Qué cambia en el modelo? |
|---|---|---|---|---|
| Horas de venta por cliente cerrado | | | `bitacora-contactos.md` | |
| Contactados por cada piloto | | | embudo | |
| Tamaño del cliente típico (métrica de valor) | | | vista por cuenta | |
| Churn o retención | | | `retencion.sql` | |
| | | | | |

## Qué aprendimos y qué decidimos

Dos o tres decisiones que salieron de estos números, con la fecha y el número que las motivó.

-

## Cambios de definición

| Fecha | Qué cambió | Por qué | Commit |
|---|---|---|---|
| | | | |
