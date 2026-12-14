# Pricing — Grupo 2 — Desafío: TenderSecure

Se empieza en la clase 12 (jueves 29 de octubre) con los dos ejercicios en papel, y se entrega
en el repositorio para el **martes 3 de noviembre**. Es la base del criterio de pricing de la
PEP 1 (5 %): precio y forma de cobro justificados con lo que el cliente gasta hoy, con las
alternativas de `competencia.md` y con lo que alguien estuvo dispuesto a hacer.

**Regla:** cada número lleva su fuente (`[E-NN]`, `competencia.md`, una ley, un sitio) o va
marcado `[H]`.

## Métrica de valor

- **Por qué unidad crece el valor para el cliente:** licitaciones (expedientes) activas que la
  empresa gestiona en la plataforma al mismo tiempo. A más licitaciones en las que el
  mandante exige antecedentes a sus proveedores, o en las que el oferente participa, más expedientes
  viven en la bóveda, más alertas de vencimiento corren y más vale tener todo centralizado y
  trazable [E-02, E-03, E-04].
- **¿El cliente puede contarla solo, sin que se la expliquen?** Sí — es el número de procesos de
  licitación que tiene abiertos hoy, algo que el responsable de licitaciones ya sabe de memoria
  sin que se lo expliquen [E-03, E-04].
- **¿Crece cuando al cliente le va bien?** Sí — una empresa que participa en más licitaciones (o a
  la que más proveedores le exigen certificación) está creciendo su actividad comercial, no
  reduciéndola; la métrica nunca penaliza al cliente por tener éxito [H, consistente con E-02 y
  E-04].
- **Forma de cobro elegida:** por tramos (planes con un tope de licitaciones activas simultáneas y
  de usuarios, según el tamaño de la empresa).
- **Por qué esa y no otra:** cobrar por transacción o por documento subestima el valor de
  mantener la bóveda y el historial vigentes entre licitaciones (el cliente sigue necesitando
  trazabilidad aunque esa semana no postule a nada). Cobrar por uso (GB, documentos subidos,
  número de licitaciones) genera una factura variable mes a mes, lo que complica la aprobación
  de Gerencia de Finanzas, el actor que paga y que hoy es la `[H]` más importante del mapa de
  valor (`propuesta-valor.md`); nadie ha confirmado todavía que este actor prefiera precio fijo
  por sobre cobro por uso, es una hipótesis `[H]`, no un dato de entrevista. Por tramos da un
  precio fijo, previsible y fácil de presupuestar, y escala con el tamaño real de la operación
  del cliente.
- **Riesgo conocido del modelo por tramos:** una empresa puede agotar el tope de licitaciones
  activas de un tramo sin necesitar las features adicionales del tramo siguiente (ej. llenar las
  20 licitaciones del plan Mejor sin necesitar el log de auditoría con hash encadenado del plan
  Óptimo), forzándola a pagar por capacidades que no usa solo para destrabar el límite de
  cantidad `[H]`. Pendiente de resolver: separar el eje de features del eje de cantidad (cobrar
  un add-on por bloque de licitaciones activas extra dentro de un mismo tramo de features) o
  validar con el experimento de precio si esto realmente frena la venta.

## Cuánto vale el problema

Para el cliente típico del actor que decide (`propuesta-valor.md`), al mes. Una o más de las
tres cuentas:

| Cuenta | Cálculo | Monto mensual | Fuente |
|---|---|---|---|
| Horas | 24 horas/mes (≈6 h/semana) de un analista "persiguiendo" por correo a otras áreas y proveedores y reordenando versiones en Drive [E-04] × ~$10.000 CLP/hora (costo cargado de un profesional administrativo, estimado) | ≈ $240.000 CLP | [H] — E-04 describe el problema cualitativamente, ningún entrevistado dio horas ni costo/hora exactos |
| Multas o pérdidas | No cuantificado: ningún entrevistado dio un monto o una probabilidad de multa por documentación incompleta o vencida | — | [H] — pendiente de validar con área legal/finanzas |
| Ventas | No cuantificado: E-04 reconoce el riesgo de quedar fuera de las bases por falta de antecedentes, pero no hay cifra de ventas perdidas ni de margen | — | [H] — mencionado en `experimento.md`, sin número |
| **Total (piso conservador)** | solo la cuenta de horas, por ser la única con algo de evidencia cualitativa | **≈ $240.000 CLP** | [H] |

## Paquetes y precio

| | Bueno | Mejor | Óptimo |
|---|---|---|---|
| Para quién (tamaño, tramo) | Pequeña empresa (ventas ≤ 25.000 UF/año, Ley 20.416) o equipo de hasta 3 personas que participa en licitaciones privadas de forma ocasional | Mediana empresa (25.000–100.000 UF/año) o área de compras/licitaciones de 4 a 15 personas con participación recurrente (varias licitaciones simultáneas al mes) [E-03, E-04] | Mediana-grande o gran empresa (>100.000 UF/año), con varias unidades o filiales y necesidad de reportar al directorio [E-02] |
| Qué incluye | El núcleo del MVP: bóveda documental por licitación, plantillas simples de requisitos (el gestor de plantillas por tipo de licitación queda para "Después"), portal para que el proveedor suba sus propios documentos, control "Día Cero", control de vencimientos con alertas por correo y registro de auditoría básico; hasta 5 licitaciones activas, 3 usuarios | Todo lo de Bueno + reportes exportables para el directorio (funcionalidad planificada para "Después" en el PRD: hasta que exista, el plan se diferencia solo por los topes), hasta 20 licitaciones activas, 10 usuarios | Todo lo de Mejor + log de auditoría inmutable con hash encadenado (el MVP lo construye para todos, pero solo este plan lo activa y permite exportarlo como evidencia verificable), roles y permisos avanzados, licitaciones y usuarios ilimitados, soporte prioritario y onboarding asistido |
| Qué lo separa del anterior | — | La capacidad para operar varias licitaciones simultáneas con un equipo mayor, y los reportes exportables que ahorran armar a mano el informe para la jefatura o el directorio [E-03, E-04] | La evidencia auditable con hash encadenado responde la alegría #1 del actor que decide ("sello de legalidad frente al directorio") [E-02], y los topes se eliminan para operar a gran escala |
| Precio mensual (más IVA) | 1,5 UF [H] | 4 UF [H] | 9 UF [H] |
| Precio anual (con descuento) | 15 UF (≈2 meses gratis) [H] | 40 UF (≈2 meses gratis) [H] | 90 UF (≈2 meses gratis) [H] |

- **Tramos de tamaño** (ventas en UF según Ley 20.416): Microempresa ≤ 2.400 UF, Pequeña
  2.400–25.000 UF, Mediana 25.000–100.000 UF, Gran empresa > 100.000 UF. Dejamos fuera a la
  microempresa porque las entrevistas no muestran a ese tramo participando recurrentemente en
  licitaciones privadas con exigencias documentales complejas [H].
- **Prueba o piloto:** sí. 30 días en el plan Mejor, sin tarjeta de crédito, con tope de 3
  licitaciones activas durante la prueba; al día 25 se avisa el término y se pide la decisión. El
  precio del plan está visible desde el día uno, no es "gratis para siempre". `[H]` si 30 días
  alcanza: `por-que-ahora.md` registra ciclos de recopilación de antecedentes de dos a tres
  semanas, lo que deja poco margen para ver un ciclo completo dentro del piloto.

## Justificación del precio del paquete del medio

| Fuente | Dato | De dónde sale |
|---|---|---|
| Lo que el cliente gasta hoy en el problema | ≈ $240.000 CLP/mes en horas de un analista persiguiendo y reordenando documentos (piso conservador, sin contar multas ni ventas perdidas) | [H], sobre relato de E-04 |
| Lo que cobra la alternativa principal | Las plataformas indirectas para oferentes (LicitaLAB, Smartoffer, Licitabien, TicLibre) cobran entre 0,5 y 5 UF/mes, pero solo alertan de licitaciones publicadas: no centralizan expedientes ni dan trazabilidad. Los competidores directos (FlowTrack, Licitamos.cl, Wherex, Artikos, SAP Ariba) cotizan en privado, sin precio público | `competencia.md` |
| Fracción del valor del problema que captura el precio | 4 UF/mes (≈ $168.000 CLP) equivalen aproximadamente al 70% de los $240.000 CLP/mes estimados como piso del problema (usando 1 UF ≈ $42.000 CLP) | cálculo, sobre cifra `[H]` |
| Lo que alguien estuvo dispuesto a hacer frente a un precio | Todavía nada: en `experimento.md`, de 4 respuestas, 1 dijo "sí" y 3 "tal vez" a *conocer* la herramienta, pero a ninguno se le mostró un precio concreto | `experimento.md` |

> Si el precio no se puede comparar con nada que el cliente ya pague, es [H] completo: va al
> experimento. Acá el precio sí se puede comparar (con las horas estimadas y con la alternativa
> indirecta), pero la comparación completa sigue siendo `[H]`: falta el dato real de horas/costo
> del cliente y falta confrontar a alguien con el precio. Por eso el experimento de abajo prueba
> exactamente eso.

## Experimento de precio

- **Creemos que** el responsable de licitaciones o el gerente de área de una empresa mediana que
  participa recurrentemente en licitaciones privadas pagaría 4 UF/mes por el plan Mejor.
- **Para verificarlo:** propuesta con precio enviada a los mismos perfiles
  entrevistados en `propuesta-valor.md` (responsables comerciales, encargados de licitaciones,
  personal jurídico), mostrando el precio del plan Mejor de forma explícita.
- **Mediremos:** cuántos contactados piden el contrato, agendan una reunión de compra o dejan una
  firma de intención de pago frente al precio mostrado.
- **Tenemos razón si:** al menos 2 de 5 empresas contactadas aceptan la propuesta con precio
  (firma de intención o solicitud de contrato).
- **Cuándo y con quién:** antes del lunes 9 de noviembre de 2026, con perfiles equivalentes a
  E-02, E-03 y E-04 (gerente de área, responsable técnica de licitaciones, analista de compras).

## Lo que todavía es [H]

- Cuánto le cuesta hoy al cliente el problema en horas y en plata: ninguna entrevista dio una
  cifra exacta; la tabla de "Cuánto vale el problema" usa una estimación propia.
- Multas o ventas perdidas por documentación incompleta o vencida: mencionadas en
  `experimento.md` y `por-que-ahora.md`, nunca cuantificadas.
- Si 1,5 / 4 / 9 UF son los precios correctos, o si hay que subirlos o bajarlos: nadie ha sido
  confrontado todavía con un precio real.
- Quién paga de verdad: `propuesta-valor.md` ya marca a Gerencia de Finanzas como la `[H]` más
  importante del mapa de valor, y el pricing hereda esa misma incertidumbre.
- Si 30 días de piloto alcanzan para ver un ciclo completo de licitación (que dura 2-3 semanas
  solo en la recopilación de antecedentes, según `por-que-ahora.md`).
