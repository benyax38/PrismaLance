# Problema y solución — Grupo PrismaLance — Desafío: <TenderSecure>

## El problema

Un enunciado de tres o cuatro líneas que responda todo esto, con las palabras de las
entrevistas:

- **Quién lo tiene** (rol y sector, no "las pymes"):
Un gerente de área que reporta a un directorio, sector telecom/TI [H] (E-01). Un responsable de proveedores, sector [H] (E-03). El responsable de las bases técnicas de un servicio clínico en un hospital público (E-04). El proveedor u oferente es un segundo usuario que sube los documentos (E-02).
- **Qué quiere lograr, y qué pasa hoy en vez de eso:**
Quiere tener, antes de comprometerse con un proveedor o de adjudicar, todos los documentos vigentes y verificados, y cumplir los plazos de cada etapa. Hoy los pide y los revisa a mano: los documentos viven en un Drive, una ejecutiva de contratos persigue a las demás unidades por correo y reuniones, y los certificados hay que pedirlos uno a uno a cada institución [E-03, E-04]. Los registros quedan desactualizados por años [E-03]. Nadie se entera si cambia el representante legal, si el proveedor fue demandado o si se redujo su dotación [E-01]. Los plazos se verifican entrando a las bases o a Mercado Público, porque el calendario interno a veces tiene datos incorrectos [E-04].

- **Cuándo le pasa, y cuántas veces** (al mes, por licitación, por factura):
En cada licitación y en cada alta de proveedor. En E-04 se piden todos los documentos de una vez y al oferente al que le falta uno lo dejan fuera. E-03 trabaja con un ciclo de actualización de 365 días. E-01 tiene contratos firmados hace 15 años sin revisar.

- **Cuánto le cuesta** (horas, multas, ventas perdidas, plata que ya gasta):
Sin cifras en horas ni pesos [H]. Lo que se dijo: una persona de contratos dedicada a perseguir documentos y plazos, y E-04 cree que una herramienta así ahorraría costos humanos [E-04]. Un proveedor que entrega tarde o con un documento tributario inválido después de ganar una licitación sería un problemón [E-03]. Documentos falsificados que obligan a una doble verificación manual [E-04].

- **Evidencia:** [E-01, E-03, E-04] para el mandante; [E-02] para el proveedor que postula.


**Enunciado:**

> Los responsables de pedir y validar documentos de proveedores u oferentes (gerente de área, responsable de proveedores, responsable de bases técnicas) deben contar, antes de contratar o adjudicar, con documentos vigentes y verificados de cada proveedor, y cumplir los plazos de cada etapa. Hoy lo hacen con un Drive, correos o a mano: los registros quedan desactualizados por años, nadie se entera si cambia un representante o el proveedor es demandado, y los plazos se revisan a mano en las bases o en Mercado Público [E-01, E-03, E-04].


**Reencuadre:** 
Problema del proveedor que postula (E-02). Armar ofertas con documentos dispersos y perder el historial cuando alguien se va. Lo bajamos a segundo usuario: solo E-02 lo respalda, es un ex empleado, y E-03 y E-04 piden que los proveedores suban sus documentos al sistema del mandante, no que cada proveedor tenga su propia bóveda.
Problema de monitorear proveedores (E-01). Detectar cambios de representante, demandas o situación tributaria, con un puntaje de riesgo. Queda para después: depende de fuentes que prohíben la extracción automatizada y E-01 dijo que el tiempo real no se justifica.
Problema de gestionar proveedores y no licitaciones (E-03). E-03 dijo que el valor puede estar más en manejar proveedores que en licitaciones. Es otra lectura posible del mismo producto y hay que validarla [H].
Problema de coordinar plazos entre unidades (E-04). Contratos, finanzas, jurídica y el área técnica no siempre cumplen los plazos de respuesta. Lo integramos como segundo problema del MVP.


## Alternativas de hoy

Lo que el cliente hace hoy en vez de usar su producto (de `competencia.md`). Suele ser una
planilla, una persona, un asesor o no hacer nada.

Drive compartido y a mano: una ejecutiva de contratos manda documentos y plazos por correo y en reuniones presenciales [E-04]. E-03 lo describe como pagarle a alguien para mantener un Drive actualizado.
Pedir certificados uno a uno a cada institución (SII, Dirección del Trabajo y otras) cada vez que se contrata [E-03].
Revisar los plazos a mano en las bases o en Mercado Público; el calendario interno a veces está mal [E-04].
Revisión manual de cada documento por una persona experta, por la falsificación [E-04]. Esta parte no se reemplaza.
Informes comerciales (Dicom/Equifax), con datos a veces desactualizados [E-01, E-02].
Mercado Público, la plataforma oficial de las licitaciones públicas [E-04]. El MVP no la reemplaza.
Planillas de Excel [H]. E-03 pidió poder importarlas.
Plataformas de licitaciones y compras (Licitamos.cl, Wherex, SAP Ariba, Artikos, FlowTrack) [H]. Nadie las mencionó.
Consultoras de auditoria o compliance [H].
No hacer nada: contratos con proveedores sin actualizar por 15 años [E-01].
## Hipótesis de solución

Tres soluciones distintas antes de elegir una (aunque sea en diez minutos):

1.Portal del mandante por licitación (la maqueta). El mandante crea la licitación con los documentos requeridos y las fechas de cada etapa, invita a los proveedores por correo, ellos suben los documentos, una persona los revisa y aprueba, y todo queda con historial y recordatorios. [E-03, E-04]
2. Repositorio permanente de proveedores. Cada proveedor mantiene sus documentos vigentes con fecha de vencimiento (por ejemplo, cada 365 días [E-03]) y el mandante los reutiliza entre licitaciones. Es la lectura de E-03 como plataforma de manejo de proveedores.
3. Bóveda del proveedor que postula. Cada oferente guarda sus propios documentos y el seguimiento de sus ofertas [E-02]. Es la hipótesis de la versión anterior.

**La que elegimos, y por qué:**
La 1, apoyada en el repositorio por proveedor de la 2: los documentos aprobados quedan guardados con su vencimiento y se reutilizan en la siguiente licitación. E-04 valoró obligar a subir los documentos en plazo y el panel de plazos, y E-03 pidió exigir toda la documentación desde el día cero y recordatorios enviados desde la plataforma. Descartamos la 3 por ahora porque solo la respalda E-02 y no resuelve el problema de quien decide y revisa. La 2 no va como producto aparte porque sin la licitación se pierden las etapas y los plazos que pidió E-04.


- **Creemos que:** Los equipos de asistencia comercial y proyectos están dispuestos a abandonar sus planillas descentralizadas a cambio de una plataforma de gestión documental que centralice archivos, firmas y aprobaciones en un historial inmutable y trazable.
- **Para verificarlo, haremos:** Maqueta en entrevista / Página de aterrizaje. (Crearemos un prototipo visual de la plataforma que muestre un tablero visual para controlar trazabilidad de estados, fechas, responsables y aprobaciones de cada licitación. También se considera recolectar opiniones mediante un formulario de consultas).
- **Y mediremos:** Cuántos entrevistados muestran interés hacia el producto dejando su correo corporativo, o cuántos entrevistados se comprometen a participar en una prueba piloto gratuita.
- **Tenemos razón si:** Al menos 3 de 5 empresas contactadas en el plazo de dos semanas solicitan acceso a la prueba piloto o dejan sus datos en la página de aterrizaje (formulario).

## Alcance del MVP

Tres problemas, tres funcionalidades, una por problema. Lo demás del "producto del semestre" del
catálogo va a "después" o a "nunca".

| Problema (ordenado) | Funcionalidad que responde | Cajón |
|---|---|---|
| 1. Reunir documentos vigentes de cada proveedor antes de contratar o adjudicar; hoy se piden uno a uno, llegan incompletos y quedan desactualizados [E-03, E-04, E-01]
 |Licitación con lista de documentos requeridos (guardable como plantilla), invitación por correo con enlace, carga del documento por el proveedor y estado por documento (pendiente, subido, en revisión, aprobado, rechazado con motivo), con fecha de vencimiento
 | Imprescindible |
| 2. Cumplir los plazos de cada etapa y de cada unidad, y no dejar vencer documentos [E-04, E-03]
| Recordatorios por correo a proveedores y responsables internos, con plazos configurables dentro de límites razonables, y un panel de licitaciones con fecha de cierre, etapa y atrasos
| Imprescindible |
| 3. No saber quién cambió, revisó y aprobó cada documento, ni qué pasó en cada licitación [E-04, E-01, E-02]
| Historial por documento y por licitación, y registro de auditoría con hash encadenado para el administrador
| Imprescindible |

**Después** (suma, pero la propuesta de valor funciona sin esto):

Importar proveedores y documentos desde una planilla de Excel [E-03].
Administrador de plantillas por tipo de licitación [E-03]. En el MVP se guarda una plantilla simple.
Criterios de revisión por documento, por ejemplo verificar el número de registro en la Superintendencia [E-04].
Recordatorio diario de los documentos más críticos y calendario completo (en construcción) [E-04].
Correos enviados desde el dominio del cliente, para que no caigan en el filtro antiphishing de quien los recibe [E-03]. El equipo lo estimó para dentro de un año.
Varios responsables o un equipo por licitación [H]. E-03 aclaró que los responsables son internos.
Informe exportable de evidencia para un directorio [E-01] y comparativa histórica entre años [E-02].
Recibos firmados con Ed25519, verificables fuera del sistema. El hash encadenado sí queda en el MVP.
API, opción auto-hospedada y open source [E-01].
Segundo producto: informe periódico de cambios en proveedores (representante, demandas) con puntaje de riesgo, mensual o bimestral [E-01]. Los 7 mil y 3.500 pesos fueron un ejemplo de E-01, no una validación.
Bóveda para el proveedor que postula [E-02].


**Nunca en este MVP** (está en el catálogo, y no es para este semestre; escribirlo protege al
equipo en diciembre):

Extraer datos automáticamente del SII, la Dirección del Trabajo o Dicom: sus términos de uso lo prohíben [E-01]. El proveedor sube los documentos.
Monitoreo en tiempo real [E-01].
Verificar automáticamente que un documento es auténtico. E-04 dice que siempre debe hacerlo una persona; el sistema registra quién revisó y aprobó.
Publicar, recibir ofertas o adjudicar en Mercado Público, o conectarse con él: el equipo no encontró una forma de integrarlo (dicho en la sesión de E-04).
Firma electrónica avanzada, propia o con un prestador acreditado (Ley 19.799) [H].
Validación legal de la empresa por el área jurídica: sigue siendo manual [E-04].
Módulo de horarios laborales: E-02 dijo que su empresa no es el caso. Es la idea anterior del equipo.
Cotizar entre proveedores, imprimir documentos, reportes avanzados e integración con ERP (objetivos secundarios del PRD).
Plataforma universal de licitaciones: E-02 dice que no existe porque los datos son privados.

**Lo que tiene que ser verdad técnicamente** (datos a los que hay que acceder, APIs, normativa):

Los correos de invitación y recordatorio llegan a la bandeja de entrada y no a spam, aun desde un dominio que no es del cliente (E-03 advirtió el riesgo): No, [H]. Hay que probarlo con cuentas de correo reales.
Un proveedor invitado entra por un enlace, ve solo su licitación y sube documentos: No, [H]. Se está viendo.
Guardar archivos con versiones inmutables en Cloudflare R2 (con *bucket lock*) y su hash en PostgreSQL: No, está propuesto
Bitácora append-only con hash encadenado y un test que detecte una alteración: No, [H].
Aislamiento entre empresas con Row-Level Security: No, falta probarlo con tests de integración.
Plazo de actualización de los documentos: E-03 usa 365 días y mencionó una norma de 5 años que no recordaba: No, [H]. Hay que verificar la norma.
Ley de Protección de Datos Personales: según E-01 entra en vigencia en diciembre, y los documentos que pide E-04 (títulos, registros de personas) son datos personales: No, [H]. Hay que verificar el texto, la fecha y las obligaciones.
Que los proveedores acepten crear una cuenta y subir balances, certificados y datos de trabajadores a un portal ajeno: No, [H]. Ningún proveedor lo ha probado.


## Mapa de historias

El camino completo del cliente, de izquierda a derecha, y debajo lo que hace falta en cada paso.
La **primera entrega** recorre el camino completo con lo mínimo en cada paso: un camino delgado,
no tres pasos gordos.

| Paso 1 | Paso 2 | Paso 3 | Paso 4 |
|---|---|---|---|
| Definir lo que se pide | Invitar y recibir|Revisar y aprobar | Seguir y dejar evidencia|
| Crear la licitación con nombre, tipo, fecha de cierre y etapas con fechas; elegir los documentos requeridos y guardarlos como plantilla; asignar responsables internos
— **primera entrega** | Invitar a un proveedor por correo con un enlace; el proveedor sube cada documento con fecha de emisión y de vencimiento; recordatorio automático por correo antes del plazo | Ver el documento, aprobarlo o rechazarlo con motivo; marcar al proveedor como documentación completa solo cuando todos sus documentos están aprobados|Panel de licitaciones por estado (en curso, en consulta, en revisión, adjudicada, cerrada) con fecha de cierre y atrasos; historial por documento y licitación; auditoría para el administrador; aviso de documentos por vencer|
| Administrador de plantillas por tipo; importar desde Excel; equipos por licitación— después |Correo desde el dominio del cliente; carga masiva de proveedores |Criterios de revisión por documento; checklist de verificación por tipo |Calendario completo; informe exportable; comparativa histórica; recibos firmados |

> Puede ir como foto de la pizarra, además de la tabla. Este mapa es el backlog que le van a pedir
> al agente en la Fase 3.

## Prototipo de baja fidelidad

- **Qué se muestra:** las pantallas del camino de la primera entrega, en papel, pizarra   sin logo ni colores (que se note que es borrador).
- **Quién lo hace y para cuándo:** Martín Alvayay 24/10/2026
- **Dónde queda** (carpeta del repositorio, fotos): 

## Entrevistas de solución

| Fecha | Rol y sector (E-NN si ya hablaron) | Qué queremos ver que hace | Siguiente paso que le vamos a pedir |
|---|---|---|---|
| 2/11/2026|E-03: Encargado de evaluación de proveedores/licitaciones, empresa de servicios, quien pide documentos a proveedores y los da de alta; sector [H] | Visto: se perdió en quién define los requisitos y quién sube; pidió Excel, plantillas por tipo, recordatorios configurables y correo desde su dominio. Falta ver: que arme una licitación real con su lista de documentos| Aceptó recibir el formulario de 11 preguntas y propuso otra reunión sin fecha. Pedir día y hora para esa reunión y su lista real de documentos tipo.|
| 5/11/2026 | E-04: responsable de bases técnicas, Servicio de Imágenes, CRS Cordillera Oriente (Peñalolén); licitaciones públicas | Visto: entendió el flujo; valoró obligar a subir en plazo y el panel de plazos; insistió en la revisión humana. Falta ver: que cargue una licitación suya con sus fechas reales. | En la transcripción no consta un paso. Pedir la lista de documentos de una licitación de equipos y una de personal (anonimizadas) y una presentación a quien aprueba compras. |

## Después de las entrevistas de solución

- **Qué cambió en el alcance:**
 El cliente pasa del proveedor que postula al mandante que pide y valida documentos; el proveedor queda como segundo usuario. El tablero bidireccional deja de estar en Nunca y entra al MVP.
Plantillas simples de requisitos (el gestor de plantillas por tipo sigue en Después), recordatorios configurables y panel de plazos pasan a imprescindibles [E-03, E-04]. Importar licitaciones desde Excel ya está construido en el prototipo (RF-11 del PRD); importar proveedores desde Excel y el correo desde el dominio del cliente quedan en Después.
La verificación automática de documentos queda fuera [E-04].
El alcance sale de las licitaciones privadas: E-04 es sector público. Hay que decidir si el MVP sirve a ambas.
E-03 sugiere que el producto puede ser más una plataforma de manejo de proveedores que de licitaciones.

- **Qué cambió en el prototipo:**
Se agregaron plantillas
Se agregaron recordatorios
Se empezó a discutir la opción de mandar avisar a oferentes

- **Qué sigue siendo [H]:**
 Que los proveedores aceptan subir sus documentos a un portal ajeno.
Cuántas licitaciones o altas hay por año y cuántas horas cuesta cada una.
Qué documentos vencen y cada cuánto (E-03 usa 365 días).
Que licitaciones privadas y públicas se resuelven con el mismo producto.

