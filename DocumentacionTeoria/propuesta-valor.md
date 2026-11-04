# Propuesta de valor — Grupo PrismaLance — Desafío: <TenderSecure>

Se empieza en la clase 10 (jueves 22 de octubre) con el ejercicio del perfil del cliente, y se
entrega en el repositorio para el **martes 27**. Es la base del 10 % de la PEP 1 (propuesta de
valor y definición del problema).

**Regla:** primero el perfil del cliente, con lo que escucharon. Después el mapa de valor.
Cada elemento lleva su fuente: el código de la entrevista (`[E-07]`, `[E-07, E-12]`) o `[H]` si
es hipótesis de ustedes.

## Actores

En B2B quien usa, quien decide, quien paga y quien recomienda suelen ser personas distintas.
Hagan un perfil por actor, empezando por el que decide.

| Actor | Rol y sector | ¿Hablamos con alguien así? (E-NN) |
|---|---|---|
| Decide | Gerente de área que reporta al directorio, telecom/TI | Sí, E-01 (lado comprador). Lado proveedor: gerente comercial/finanzas/general, que firma según E-02. No entrevistado |
| Usa | Asistente/analista que arma ofertas y reúne certificados, servicios/aduanas | E-02 |
| Paga | Gerente de finanzas/administración o el mismo gerente de área | No |
| Recomienda | RRHH (controla PreviRed), Legal/Compliance, TI/Seguridad | No |

## Perfil del cliente — <actor que decide>

Ordenen cada lista de más a menos importante. Las tres primeras de cada una son las que importan.

### Trabajos (lo que intenta lograr, sin nombrar su producto)
(funcional / social / emocional) … [E-NN]
1. Funcional: saber que sus proveedores y contratistas siguen siendo aptos (representante vigente, sin demandas nuevas, situación tributaria, dotación real). [E-01]
2. Social: rendir cuentas cada mes al directorio con información que no puedan cuestionar. [E-01]
3. Funcional: cumplir seguridad de la información y la ley de protección de datos personales, que según E-01 entra en vigencia en diciembre. [E-01]

### Frustraciones (resultados no deseados, obstáculos, riesgos; con cifra o ejemplo)

1. Contratos que nadie actualiza. Tiene contratos firmados hace 15 años con proveedores y asegura que los representantes cambiaron. [E-01]
2. Se entera tarde o nunca de que un contratista fue demandado o se achicó. Ejemplo: de 15 trabajadores a 5, mientras él tiene 17 personas en el sur dependiendo de contratistas. [E-01]
3. Un hallazgo sin evidencia no le sirve. El directorio preguntará por firma digital, ClaveÚnica o sello, y le preocupa que el sistema sea vulnerado y la información alterada. [E-01]
4. Las fuentes oficiales no se pueden consultar a repetición (el SII bloquea), así que solo existen informes puntuales. [E-01]

### Alegrías (requeridas, esperadas, deseadas, inesperadas)

1. Requerida: evidencia verificable y autenticada de cada hallazgo. [E-01]
2. Esperada: aviso automático por correo con frecuencia discreta (mensual o bimestral), sin tiempo real. [E-01]
3. Deseada: producto portable, transversal, integrable a su sistema y de preferencia open source. [E-01]
4. Inesperada: aún no tenemos ninguna.

## Perfil del cliente — <actor que usa> (si aplica)

### Trabajos (lo que intenta lograr, sin nombrar su producto)
(funcional / social / emocional) … [E-NN]
1. Funcional: armar y enviar la oferta completa en 2 a 3 semanas, con balances, F-29, certificados de cotizaciones, Inspección del Trabajo, demandas laborales y accidentes. [E-02]
2. Funcional/social: que cada documento esté firmado por alguien con poderes vigentes (certificado de vigencia de poderes). [E-02]
3. Funcional: saber en qué quedó cada licitación, hacer seguimiento y entender por qué se pierde. [E-02]

### Frustraciones (resultados no deseados, obstáculos, riesgos; con cifra o ejemplo)

1. Conseguir certificados es lo que más tiempo quita. Están en SII, PreviRed, Inspección del Trabajo y Dicom, en sitios distintos. PreviRed exige pasar por RRHH y Dicom cobra por certificado o licencia. [E-02]
2. Se pierde la trazabilidad. Los documentos quedan sueltos en carpetas o en un cajón, y cuando quien llevaba las licitaciones renuncia se va el conocimiento. [E-02]
3. Licitaciones que nunca se responden y no hay dónde ver si el correo llegó ni si se hizo seguimiento. [E-02]
4. Datos desactualizados. Dicom mostraba información antigua de su propia empresa, y si cambia el representante legal el documento pierde vigencia. [E-02]

### Alegrías (requeridas, esperadas, deseadas, inesperadas)

1. Un sitio central con todo lo firmado y enviado, con historial de quién subió, cuándo, quién aprobó y las firmas. [E-02]
2. Tablero por licitación o cliente con documentos, correos, respuesta y tiempos. [E-02]
3. Firma digital, más fidedigna que la manuscrita (registra IP y más datos). [E-02]
4. Historial de varios años para saber por qué siempre pierde y qué ofrecer distinto. [E-02]

## Mapa de valor

### Productos y servicios

- (no solo software: carga inicial, capacitación, soporte…)

- Repositorio web con versiones e historial por documento.
- Alertas de vencimiento (certificados, personerías, contratos).
- Tablero de seguimiento por licitación o cliente.
- Vista “documento ↔ responsable ↔ firmante” para ver el impacto si alguien se va y facilitar el traspaso. [H]
- Checklist y plantillas de documentos habituales.
- Registro de firma electrónica o integración con firma avanzada. [H]
- Roles, bitácora de auditoría y política de datos y seguridad.
- Carga inicial (migración de carpetas), capacitación y soporte.
- Opcional, segundo producto: recordatorio periódico para renovar y comparar certificados de proveedores. [E-01]

### Aliviadores de frustraciones

Cada uno dice a qué frustración del perfil responde.

(D = perfil Decide, U = perfil Usa; el número es el de la lista) 

| Aliviador | Frustración que alivia (número de la lista) |
|---|---|
| Alertas de vencimiento, con campo “representante vigente” y fecha del certificado | D1, U4 |
| Recordatorio periódico para recargar certificados y compararlos con el anterior (el cliente los sube; no consultamos el SII) | D2 |
| Cada dato guarda fecha, fuente, quién lo cargó y firma, y se puede exportar | D3 |
| Revisión discreta, sin tiempo real, con costo bajo | D4 |
| Repositorio central con roles y vista de traspaso | U2 |
| Tablero con estados y recordatorios de seguimiento | U3|
| Reutilizar certificados aún vigentes y checklist (no elimina la descarga en origen, solo la reduce) | U1 |

### Creadores de alegrías

| Creador | Alegría que produce (número de la lista) |
|---|---|
| Informe exportable con evidencia para el directorio | D1 |
| Aviso por correo con periodicidad configurable | D2 |
| API y opción auto-hospedada/open source | D3 |
|  Historial de quién subió, cuándo, quién aprobó y firmas | U1 |
| Tablero por licitación o cliente | U2 |
| Firma electrónica con huella de auditoría | U3 |
| Comparativa histórica de licitaciones (resultado y motivo) | U4|


## Encaje

- **Lo que sí atendemos:** D1, D2, D3 y D4, y U1 a U4 (U1 solo en parte). Alegrías D1 a D3 y U1 a U4.
- **Lo que dejamos fuera a propósito, y por qué:**
  - Monitoreo en tiempo real. E-01 dice que no se justifica, el SII bloquea consultas repetidas y un cambio societario toma al menos un mes.
  - Scraping del SII, Inspección del Trabajo y similares, porque sus términos de uso lo prohíben. [E-01, H]
  - Módulo de horarios laborales. E-02 dijo que su empresa no es el caso y que busquemos una con horario fijo.
  - Plataforma universal de licitaciones. E-02 dice que no existe algo así porque los datos son privados.
- **Cuántas de las tres primeras de cada lista son `[H]`:** 0 en trabajos, 0 en frustraciones y 0 en alegrías, en ambos perfiles. Ese número engaña por dos razones: el orden de importancia lo puse yo, y “el efecto de que un empleado se vaya” solo aparece en E-02, de pasada.
- **La `[H]` más importante:** que un gerente (quien paga) está dispuesto a pagar por trazabilidad documental. Los precios de E-01 (7 mil o 3.500 pesos) fueron un ejemplo suyo, no una validación. No tengo experimento.md, así que no sé si es el supuesto más riesgoso de ahí. Si no lo es, hay que verificarlo con un precio concreto en la próxima entrevista

## Frente a la competencia

Criterios que el cliente compara al elegir (salen de `competencia.md`) y qué hacen con cada uno.

| Criterio | La alternativa de hoy | Nosotros | Acción (eliminar / reducir / incrementar / crear) |
|---|---|---|---|
| Frecuencia de actualización  | Informes puntuales (Dicom) o nunca [E-01] | Revisión discreta periódica  | Incrementar |
|  Evidencia verificable | Firma manuscrita y PDFs sueltos [E-02] | Registro con fecha, autor y firma electrónica | Incrementar |
| Centralización y trazabilidad | Carpetas, cajón, correo [E-02] | Repositorio con historial | Crear |
| Esfuerzo para reunir certificados | Manual en 4 o más sitios [E-02] | Reutilizar vigentes y recordar renovación | Reducir |
| Tiempo real | Inviable [E-01] | No lo ofrecemos | Eliminar |
| Portabilidad e integración | Cada empresa con su plataforma [E-02] | API y opción open source | Crear |
| Costo | Dicom por certificado o licencia [E-02] | Por definir | Por definir |
FALTA

## La frase

Para gerentes y equipos comerciales de empresas de servicios que participan seguido en licitaciones y hoy tienen sus documentos dispersos en carpetas y correos, TenderSecure es un sistema web de trazabilidad documental que centraliza cada documento con su historial (quién lo subió, quién lo firmó, cuándo vence) y avisa antes de que expire. A diferencia de carpetas compartidas, correo y planillas, deja evidencia verificable y no depende de la persona que se fue.

> Prueba: ¿alguien del segmento podría leerla y decir "eso no es para mí"? Si nadie podría, no
> está diciendo nada.
