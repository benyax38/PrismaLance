# Modelo de negocio — Grupo 2 — Desafío: TenderSecure

Se escribe en la clase 13 (martes 3 de noviembre), el día en que cierran los experimentos, y
queda en el repositorio antes de salir de la sala. Es la base del criterio de modelo de negocio
de la PEP 1 (5 %) y, junto con `pricing.md` y `unit-economics.md`, del componente completo
(15 %).

**Regla:** cada bloque del canvas lleva su fuente (`[E-NN]`) o va marcado `[H]`. Un canvas con
muchas `[H]` es honesto; uno sin marcas no se puede leer.

## Tarjeta de aprendizaje (cierre del experimento)

Se llena con el criterio que fijaron en `experimento.md`, sin cambiarlo.

- **Creíamos que:** Los equipos de asistencia comercial y proyectos están dispuestos a abandonar
  sus planillas descentralizadas a cambio de una plataforma de gestión documental que centralice
  archivos, firmas y aprobaciones en un historial inmutable y trazable.
- **Para verificarlo hicimos:** Una maqueta visual de la plataforma mostrada en entrevista
  (tablero de trazabilidad de estados, fechas, responsables y aprobaciones) junto con un
  formulario de consultas enviado a entrevistados anteriores y nuevos posibles interesados.
- **El criterio era:** Al menos 3 de 5 empresas contactadas, en el plazo de dos semanas,
  solicitan acceso a la prueba piloto o dejan sus datos en la página de aterrizaje (formulario).
- **Observamos:** 4 respuestas a la pregunta 11 del formulario ("¿Estaría interesado/a en
  conocer o evaluar una herramienta enfocada exclusivamente en mantener la trazabilidad
  documental de las licitaciones?"): 1 "Sí" absoluto [E-04] y 3 "Tal vez, dependiendo de sus
  características" (incluido un perfil externo no entrevistado, una abogada). No se alcanzó la
  muestra de 5 empresas dentro del plazo.
- **De eso aprendimos que:** Hay señales de que el negocio que corresponde a nuestro supuesto más
  riesgoso existe, aunque aún no es posible afirmarlo con solo 4 respuestas, un único "sí" y ninguna conversión
  dura (nadie dejó correo ni se comprometió aún con un piloto concreto).
- **Lo que todavía no sabemos:** Si quien paga (Gerencia de Finanzas, `[H]` en
  `propuesta-valor.md`) aprueba el gasto frente a un precio real; si 1,5/4/9 UF son los números
  correctos; y si el canal de venta directa por contacto personal escala más allá
  de los entrevistados que el equipo ya conocía.

## Decisión

Marquen una y justifíquenla con lo observado, no con lo que querían:

- [x] **Perseverar:** el criterio se cumplió o casi, y lo aprendido no cambia la pieza central.
- [ ] **Redefinir** (nivel 1 del catálogo, libre y documentado): cambia una pieza: ¿cuál?
  (segmento / necesidad / canal / forma de cobrar / alcance). Registrar también en la bitácora de
  decisiones, con fecha.
- [ ] **Concluir que no hay negocio** (nivel 3, resultado aprobado en la PEP 1): el problema
  existe pero nadie paga, o los números no cierran. ¿Qué número falla y qué tendría que ser
  distinto?

**Por qué:** El criterio pedía 3 de 5 con una conversión dura (acceso a piloto o datos en
formulario); lo que obtuvimos fue 4 respuestas (1 sí y 3 tal vez), pero cualitativas y sin compromiso firme, y
con una muestra que no llegó a 5. No es un cumplimiento limpio del número, pero tampoco contradice
la pieza central del modelo (que el problema de trazabilidad documental es real y que el actor que
usa y el que decide lo reconocen, `[E-02, E-03, E-04]`). No hay evidencia que obligue a cambiar
segmento, canal o forma de cobro todavía — lo que falta es profundidad de muestra, no una señal
negativa. Por eso perseveramos y dejamos las preguntas de pago y precio para el experimento de
precio de `pricing.md`, que es el siguiente paso ya planificado, no una redefinición.

## Business Model Canvas

| Bloque | Contenido | Fuente |
|---|---|---|
| **Segmentos de clientes** (quién decide y paga; de `propuesta-valor.md`) | Empresas medianas y grandes (25.000 UF/año en adelante, Ley 20.416) que participan recurrentemente en licitaciones privadas o exigen antecedentes a sus proveedores. Decide: Gerente de Área / Gerente Comercial / Directorio. Usa: Responsable Técnica de Licitaciones / Analista de Compras. Recomienda: Encargado de Cumplimiento / Área Jurídica. Paga: Gerencia de Finanzas / Administración. | [E-01] (decide, Telecomunicaciones/Datacenters) / [E-03, E-04] (usa, Servicios y Hospital/CRS) / [E-04] (recomienda) / [H] (paga) |
| **Propuesta de valor** (la frase de Moore) | Para empresas mandantes y áreas técnicas de compras que necesitan asegurar el cumplimiento documental de sus proveedores sin perder de vista los plazos legales, TenderSecure es un sistema de trazabilidad y expediente digital que garantiza que ningún contratista inicie un trabajo sin el 100 % de los respaldos verificados y auditables. A diferencia de la gestión manual mediante Google Drive y la persecución de proveedores por correo electrónico, automatiza los recordatorios y mantiene un historial inmutable de cada archivo para presentar evidencia legítima ante fiscalizadores y directorios. | `propuesta-valor.md` |
| **Canales** (cómo se entera, evalúa, compra, recibe y obtiene soporte) | Se entera: contacto directo del equipo (correo/reunión) con responsables de licitaciones ya entrevistados o referidos por ellos. Evalúa: demo del tablero + piloto de 30 días en el plan Mejor. Compra: venta consultiva directa (sin autoservicio de pago todavía). Soporte: canal directo con el equipo en planes Bueno/Mejor, onboarding asistido y soporte prioritario en el plan Óptimo. | [H] — ningún entrevistado llegó a comprar ni fue captado por un canal distinto al contacto directo del equipo; `competencia.md` muestra que los competidores directos (FlowTrack, Licitamos.cl, Wherex) también venden por demo y contacto comercial, no por autoservicio |
| **Relaciones con clientes** (entrada, soporte, permanencia; cuánto es autoservicio y cuánto una persona) | Entrada asistida (demo + piloto guiado). Soporte por correo/ticket en Bueno y Mejor; soporte prioritario y onboarding asistido en Óptimo. Permanencia ligada a que el expediente histórico y el log de auditoría viven en la plataforma: migrarse implica perder trazabilidad acumulada, lo que encarece el cambio de proveedor para el cliente. | `pricing.md` (paquetes) / [H] el efecto de retención del historial acumulado no está probado con un cliente real todavía |
| **Fuentes de ingreso** (de `pricing.md`: métrica de valor, paquete, precio) | Suscripción mensual o anual por tramos, cobrando por licitaciones activas simultáneas y usuarios: todos los planes incluyen el núcleo del MVP (bóveda, alertas, plantillas simples, portal de proveedores y registro de auditoría básico); Bueno 1,5 UF/mes (5 licitaciones, 3 usuarios), Mejor 4 UF/mes (20 licitaciones, 10 usuarios, reportes exportables), Óptimo 9 UF/mes (ilimitado, log de auditoría con hash encadenado, roles avanzados). Precio anual con ~2 meses gratis. Piloto gratuito de 30 días en el plan Mejor. | `pricing.md` — precios marcados `[H]`, sin confrontar aún con un cliente real (experimento de precio en curso, cierra 9 de noviembre de 2026) |
| **Recursos clave** (equipo, software, datos propios o públicos) | Equipo de desarrollo (Vue/Go/PostgreSQL), la plataforma SaaS misma (bóveda documental, motor de alertas, plantillas), la infraestructura (un servidor con Docker donde corren la aplicación y PostgreSQL, y Cloudflare R2 para guardar los documentos con bloqueo contra borrado), y los datos propios que se acumulan por cliente (historial de licitaciones, documentos, bitácora de auditoría). | `por-que-ahora.md` (stack técnico) / `DocumentacionLab/Architecture.md` |
| **Actividades clave** (construir, mantener datos, vender, dar soporte) | Construir y mantener la plataforma (bóveda, alertas, plantillas, log de auditoría), vender por contacto directo y demo, dar soporte y onboarding, y mantener actualizado el catálogo de requisitos documentales por tipo de licitación. | `propuesta-valor.md` (mapa de valor) / `por-que-ahora.md` |
| **Socios clave** (APIs y datos del Estado, pasarela, nube, socio financiero si aplica) | Nube: DigitalOcean para el servidor (aplicación y PostgreSQL) y Cloudflare R2 para los documentos. Pasarela de pago: Transbank (la comisión con tarjeta más baja, 2,29 % + IVA en crédito) o Flow (más cara, pero reúne tarjetas y transferencias en un solo contrato). Posible integración futura con datos abiertos de ChileCompra; posible socio de firma electrónica. Ninguno está contratado ni confirmado hoy: son los proveedores cotizados. | `Cotizacion.md` (nube y pasarela, precios públicos al 14-12-2026) / `[H]` — ChileCompra y firma electrónica siguen como integraciones futuras no validadas (`por-que-ahora.md`) |
| **Estructura de costos** (fijos / variables / conseguir al cliente; los números van en `unit-economics.md`) | Fijos: desarrollo y mantención del equipo; nube ≈ $14.800/mes (servidor de 2 GB con respaldos ≈ US$14,4; R2 gratis bajo 10 GB), que repartida entre 4 clientes da ≈ $3.700 por cliente. Variables por cliente: pasarela ≈ 2,7 % del cobro con IVA (≈ $4.600 sobre el plan Mejor) y ~1 h de soporte al mes ($15.000). Costo de servir total ≈ $23.300 por cliente al mes (margen bruto ≈ 86 %). Adquisición: horas del equipo en contacto, demos y entrevistas, sin gasto en pauta; CAC ≈ $225.000. | `Cotizacion.md` (nube y pasarela) / `unit-economics.md` (margen y CAC) / `[H]` (horas de soporte y de venta) |

**¿Cuenta una sola historia?** Lean los nueve bloques seguidos. Si el canal no puede pagar con
el precio, o el socio del que dependen no existe, anótenlo aquí:

- El canal (contacto directo + demo) calza con el precio (venta consultiva, no autoservicio
  masivo, consistente con 1,5–9 UF/mes), pero el bloque que no cierra todavía es quién paga: el
  segmento que "usa" y al que hoy llegamos por entrevistas (`responsable de licitaciones`,
  `analista de compras`) no es el mismo actor que "decide" presupuesto (`Gerencia de Finanzas`,
  `[H]`). Si Finanzas no aprueba el gasto frente al precio real, el canal actual (convencer al
  usuario) no alcanza para cerrar la venta — habría que agregar a la jefatura/gerencia en el
  proceso de venta, no solo al usuario operativo.

## Las tres hipótesis que faltan

Las `[H]` del canvas que, si son falsas, hunden el modelo. Son las primeras que se prueban en
la Fase 3.

| Hipótesis (bloque) | Cómo la van a probar | Cuándo |
|---|---|---|
| 1. Gerencia de Finanzas aprueba pagar 4 UF/mes por el plan Mejor frente a un precio explícito (bloque: Fuentes de ingreso / Segmentos de clientes) | Experimento de precio ya definido en `pricing.md`: propuesta con precio y firma de intención enviada a perfiles equivalentes a E-02, E-03 y E-04 | Antes del lunes 9 de noviembre de 2026 |
| 2. El contacto directo del equipo (sin canal comercial externo) consigue nuevas empresas más allá de la red de entrevistados actual (bloque: Canales) | Contactar en frío a 5 empresas nuevas que no fueron entrevistadas, con el mismo guion/demo, y medir cuántas agendan una reunión | Próximas dos semanas de Fase 3 |
| 3. El historial acumulado (expediente + log de auditoría) genera suficiente costo de cambio para retener al cliente después del piloto (bloque: Relaciones con clientes) | Medir en el piloto de 30 días si, al avisar el término, el cliente pide extender o pagar antes de perder acceso al historial, versus simplemente dejar de usar la plataforma | Durante y al cierre del piloto de 30 días (`pricing.md`) |

## Lo que cambió respecto del desafío del catálogo

En septiembre pensábamos en una plataforma general de seguimiento de licitaciones para cualquier
empresa que participara en procesos de compra, con foco en no perder plazos. Las entrevistas
(`E-02, E-03, E-04`) mostraron que el dolor mejor pagado no es solo "no perder un plazo", sino que
el actor que decide necesita evidencia legal auditable frente al directorio cuando cambia el
representante de un proveedor o cuando se le exige rendir cuentas de un expediente. Por eso
angostamos el segmento a empresas medianas y grandes con exigencias de compliance, con 
forma de cobrar "por tramos de licitaciones activas" (`pricing.md`),
y subimos el log de auditoría inmutable con hash encadenado de característica secundaria a
diferenciador central frente a la competencia (`competencia.md`, `propuesta-valor.md`).
