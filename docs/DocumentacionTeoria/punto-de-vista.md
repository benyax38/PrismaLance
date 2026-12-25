# Punto de vista — Grupo 2 (PrismaLance) — Desafío: TenderSecure (Trazabilidad documental de licitaciones)

De las conversaciones al problema que el equipo decide resolver. Se construye en la clase 07 (martes 13 de octubre) y es la base de la propuesta de valor de la Fase 2.

**Regla:** todo sale de lo que escucharon. Lo que nadie les dijo y ustedes suponen va marcado como *hipótesis* (`[H]`).

## Con quién hablamos

| Código | Rol y sector | Fecha | ¿Propia o del banco? |
|---|---|---|---|
| E-01 | Analista de Infraestructura / Gerente de área, sector telecom/TI `[H]` | 01/10/2026 | Propia |
| E-02 | Gerente Comercial / Ex analista de licitaciones, sector corredores de seguros | Octubre 2026 `[H]` | Propia |
| E-03 | Encargado de evaluación y alta de proveedores, empresa de servicios (`[H]` sector específico) | 02/11/2026 | Propia |
| E-04 | Responsable de bases técnicas, Servicio de Imágenes, hospital público | 05/11/2026 | Propia |

> Todos los códigos corresponden a conversaciones propias del equipo, anonimizadas por rol y sector sin nombres de personas ni de organizaciones.

## Mapas de empatía

### E-01 — Analista de Infraestructura / Gerente de área (sector telecom/TI)

- **Dice:** *"Nadie se entera si cambia el representante legal, si el proveedor fue demandado o si se redujo su dotación"* `[E-01]`; advirtió además que el monitoreo en tiempo real no se justifica y que extraer datos automáticamente desde portales del Estado está prohibido por sus términos de uso `[E-01]`.
- **Hace:** Mantiene contratos firmados hace hasta 15 años sin revisión periódica de vigencia ni cambios societarios, apoyándose en informes comerciales puntuales que suelen tener datos desactualizados `[E-01]`.
- **Piensa:** Que asumir el riesgo de no revisar antecedentes antiguos es preferible a montar integraciones complejas o arriesgar bloqueos legales por extracción automatizada desde portales públicos `[E-01]`.
- **Siente:** Incertidumbre frente a la vulnerabilidad de la información y la falta de un respaldo objetivo para reportar el estado real de los proveedores ante el directorio `[E-01]`.

### E-02 — Gerente Comercial / Ex analista de licitaciones (sector corredores de seguros)

- **Dice:** *"Cuando el analista que armaba la oferta renuncia o se va, se pierde todo el historial"* `[E-02]`; señaló que reunir certificados en SII, PreviRed, Dirección del Trabajo y Dicom es un *"cacho"* monumental por estar en portales separados `[E-02]`.
- **Hace:** Gestiona expedientes y respaldos en carpetas compartidas y archivos sueltos, verificando manualmente vigencia de poderes y antecedentes antes de comprometer una operación `[E-02]`.
- **Piensa:** Que las plataformas de búsqueda de licitaciones resuelven encontrar negocios, pero dejan completamente descubierto el control interno de versiones y la integridad del expediente frente a alteraciones `[E-02]`.
- **Siente:** Temor a adjudicar o cerrar acuerdos con proveedores que presentan problemas legales o documentos vencidos detectados cuando ya es tarde, quedando sin evidencia trazable ante fiscalizaciones `[E-02]`.

### E-03 — Encargado de evaluación y alta de proveedores (empresa de servicios)

- **Dice:** Describió el proceso actual como *"pagarle a alguien para mantener un Drive actualizado"* `[E-03]`; advirtió que un proveedor que entrega tarde o con un documento tributario inválido tras ganar una licitación *"sería un problemón"*, y pidió exigir toda la documentación desde el día cero con recordatorios enviados desde el dominio del cliente para no caer en spam `[E-03]`.
- **Hace:** Opera con un ciclo de actualización de 365 días, persiguiendo a proveedores y áreas internas por correo electrónico y pidiendo certificados uno a uno cada vez que se contrata o evalúa `[E-03]`.
- **Piensa:** Que el mayor valor operativo está en ordenar el manejo continuo de proveedores y estandarizar requisitos mediante plantillas por tipo de proceso `[E-03]`.
- **Siente:** Frustración por el tiempo perdido persiguiendo antecedentes incompletos por correo y preocupación de que las notificaciones automáticas sean bloqueadas por filtros *antiphishing* corporativos `[E-03]`.

### E-04 — Responsable de bases técnicas, Servicio de Imágenes (hospital público)

- **Dice:** Calificó la gestión actual en Drive, correos y reuniones como un proceso *"súper arcaico"* `[E-04]`; enfatizó que *"la revisión de cada documento debe hacerla siempre una persona experta por el riesgo de falsificación"* y que al oferente al que le falta un papel *"lo dejan fuera"* `[E-04]`.
- **Hace:** Coordina a mano las revisiones técnicas, financieras y jurídicas entre unidades internas y verifica las fechas límite directamente en las bases o en Mercado Público porque el calendario interno suele tener datos incorrectos `[E-04]`.
- **Piensa:** Que una herramienta que centralice plazos y obligue a los oferentes a subir todos los respaldos en fecha ahorraría horas significativas de trabajo administrativo, pero jamás puede reemplazar el juicio experto en documentos clínicos o legales `[E-04]`.
- **Siente:** Sobrecarga operativa al perseguir respuestas entre unidades internas y presión por cumplir plazos estrictos sin margen para errores documentales `[E-04]`.

## Patrones

- **Se repite:**
  - **Fragmentación y pérdida de trazabilidad:** En `E-01`, `E-02`, `E-03` y `E-04`, los expedientes viven dispersos entre Google Drive, correos electrónicos, carpetas físicas y planillas sueltas, sin control de versiones ni historial confiable cuando rota el personal.
  - **Persecución manual de plazos y documentos:** En `E-03` y `E-04`, una persona dedica horas administrativas a perseguir a proveedores y unidades internas para reunir antecedentes y vigilar vencimientos antes de adjudicar.
  - **Exigencia de cumplimiento total desde el inicio:** Tanto `E-03` como `E-04` coinciden en que un proveedor sin el 100 % de sus documentos vigentes y aprobados no puede avanzar ni ser adjudicado.
- **Nos sorprendió:**
  - **El foco está en proteger al mandante, no al proveedor:** Al empezar creíamos que el cliente principal era el proveedor armando postulaciones (`E-02`), pero `E-03` y `E-04` demostraron que el dolor crítico y el poder de decisión están en el **mandante** que exige y valida los antecedentes.
  - **Inviabilidad de automatizar validación legal y scraping:** Esperábamos automatizar la extracción desde portales públicos y la verificación de autenticidad, pero `E-01` y `E-02` descartaron el *scraping* por términos de uso y bloqueos, y `E-04` confirmó que detectar documentos falsos requiere revisión humana experta.

## Punto de vista

**Los responsables de exigir y validar antecedentes de proveedores en empresas y organismos mandantes (gerentes de área, encargados de proveedores y responsables de bases técnicas)** necesitan **centralizar la recepción documental, exigir el cumplimiento completo antes de evaluar, controlar los plazos de vigencia y conservar un historial auditable de cada revisión** porque **hoy gestionan el proceso a mano entre correos, carpetas de Drive y calendarios desactualizados, invirtiendo horas en perseguir respaldos y exponiéndose a adjudicar a proveedores con documentos vencidos, incompletos o sin trazabilidad ante auditorías y directorios**.

- **Basado en:** `E-01`, `E-02`, `E-03`, `E-04`
- **¿Qué parte es hipótesis?:** La disposición real de la Gerencia de Finanzas (`[H]`) a pagar una suscripción SaaS frente al costo oculto de mantener personal administrativo haciendo la gestión manual, que licitaciones privadas y públicas puedan resolverse exactamente con el mismo flujo (`[H]`), y que los proveedores acepten subir sus antecedentes a un portal externo del mandante (`[H]`).

## ¿Cómo podríamos...?

1. ¿Cómo podríamos impedir que un proceso de licitación o alta avance si el proveedor no ha entregado la totalidad de sus documentos vigentes, reduciendo la persecución manual por correo electrónico?
2. ¿Cómo podríamos mantener bajo control los vencimientos documentales y las etapas críticas entre distintas unidades internas sin depender de revisión manual en carpetas o calendarios externos?
3. ¿Cómo podríamos entregar al mandante un expediente único y un historial de auditoría inmutable que respalde cada aprobación frente a directorios y fiscalizaciones, respetando la revisión humana experta?

## Qué preguntar en la próxima conversación

- **Al tomador de decisión financiera (Gerencia de Finanzas / Administración `[H]`):** ¿Cuánto tiempo y presupuesto mensual estiman que consume hoy la gestión y revisión manual de documentos de proveedores, y bajo qué modelo de cobro aprobarían contratar una plataforma SaaS para resolverlo?
- **A los proveedores/oferentes (`[H]`):** ¿Qué fricciones o reparos tendrían para crear un acceso y cargar directamente sus balances, certificados previsionales y poderes vigentes en un portal exigido por el mandante?
- **A responsables de compras y área legal (`E-03`, `E-04`):** ¿Cuántas licitaciones o altas de proveedores gestionan al año, qué lista exacta de documentos exigen por rubro y qué plazos legales o internos de caducidad aplican a cada uno?
