# Unit economics — Grupo 2 — Desafío: TenderSecure (Trazabilidad documental de licitaciones)

La clase 14 (jueves 5) se suspendió por paro: los slides completos están en UVirtual y la versión
comprimida se dicta el martes 10. Este archivo se entrega **con el informe, el lunes 16 de
noviembre, 23:59**, y queda también en el repositorio.
Es la sección de unit economics del informe y el tercer archivo del componente de modelo de
negocio de la PEP 1 (con `pricing.md` y `modelo-negocio.md`).

**Regla:** nadie tiene clientes todavía; los números son estimaciones. La rúbrica premia los
supuestos explícitos con fuente y el análisis de sensibilidad, no la precisión. Cada número con
su fuente (`[E-NN]`, `pricing.md`, cotización, benchmark citado) o con `[H]`. Todo mensual.

## Supuestos

| Supuesto | Valor | Fuente o [H] | Confianza (alta / media / baja) |
|---|---|---|---|
| Cliente típico (tamaño, métrica de valor) | Mediana empresa (25.000–100.000 UF/año) que participa recurrentemente en licitaciones privadas, con ~10 licitaciones activas simultáneas → plan Mejor (tope 20) | [E-03, E-04], `pricing.md`; las ~10 activas son [H] | media |
| Precio del paquete medio | 4 UF/mes + IVA ≈ $168.000 (1 UF ≈ $42.000) | `pricing.md` | baja (nadie ha visto el precio todavía) |
| ARPA (ingreso promedio por cuenta al mes) | $168.000 (supone que todos los clientes toman el plan Mejor; la mezcla con Bueno/Óptimo va en la sensibilidad) | cálculo | baja |
| Costo de servir por cliente al mes (nube, pasarela, soporte) | ≈ $23.300: nube prorrateada ≈ $3.700 (servidor + respaldos + R2 ≈ $14.800/mes entre 4 clientes) + pasarela Transbank 2,29 % + IVA ≈ $4.600 + 1 h de soporte × $15.000 | Cotización (`Cotizacion.md`); el soporte es [H] | media (la nube por cliente depende de cuántos clientes haya) |
| Margen bruto | ≈ 86 % | cálculo | media |
| Churn mensual | 4 % | [H]: dentro del rango "bueno" de 2,5–5 % mensual para SaaS B2B de pymes y mediana empresa (Lenny's Newsletter) y del 3–7 % citado para SaaS de pymes (Vena); ver Benchmarks | baja |
| Horas de venta por cliente cerrado | 3 h por empresa contactada (correo, demo, seguimiento, propuesta) ≈ 15 h por cliente cerrado | [H], sobre `experimento.md` (4 h de contacto + 30 min por entrevista) | baja |
| Valor de la hora de venta | $15.000 | [H] | media (dado por el curso) |
| Clientes contactados por cada uno cerrado | 5 (1 de cada 5 cierra) | [H] — más conservador que la meta de 2 de 5 del experimento de precio (`pricing.md`); `experimento.md` solo midió interés (1 sí y 3 tal vez de 4), no cierres | baja |
| Otros costos de llegar (avisos, comisión del canal) | $0 (venta directa, sin pauta ni canal) | `modelo-negocio.md` | alta |
| CAC | 3 h × $15.000 × 5 + $0 = $225.000 | cálculo | baja |

## La cuenta

| Métrica | Fórmula | Valor |
|---|---|---|
| ARPA | precio del plan Mejor (cobro por tramos: no se multiplica por la métrica de valor) | $168.000 |
| Margen bruto | (ARPA − costo de servir) ÷ ARPA | (168.000 − 23.278) ÷ 168.000 ≈ 86 % |
| Vida promedio del cliente | 1 ÷ churn mensual | 1 ÷ 0,04 = 25 meses |
| LTV | ARPA × margen ÷ churn | 144.722 ÷ 0,04 ≈ $3.618.000 |
| CAC | horas × valor hora × (contactados ÷ cerrados) + otros | 3 × 15.000 × 5 + 0 = $225.000 |
| LTV / CAC | LTV ÷ CAC | ≈ 16 |
| Payback | CAC ÷ (ARPA × margen) | 225.000 ÷ 144.722 ≈ 1,6 meses |

**¿Cierra, y qué lo hace cerrar?** En el caso base cierra con holgura (LTV/CAC ≈ 16, payback
menor a 2 meses). Lo que lo hace cerrar es un CAC bajo, propio de una venta directa hecha por el
equipo sin pauta ni comisiones; justamente ese es el supuesto con menos evidencia.

## Sensibilidad

El supuesto más incierto es: **los contactados por cada cliente cerrado (el CAC)**. Nadie ha
pagado todavía, y la campaña de correos en frío casi no produjo reuniones (informe, sección 7),
así que la conversión real podría ser bastante peor que 1 de cada 5.

| Escenario | Supuesto movido | LTV | CAC | LTV/CAC | Payback |
|---|---|---|---|---|---|
| Base | 5 contactados por cierre | $3.618.000 | $225.000 | ≈ 16 | 1,6 meses |
| Pesimista (supuesto al doble o a la mitad) | 10 contactados por cierre | $3.618.000 | $450.000 | ≈ 8,0 | 3,1 meses |
| Optimista | 2,5 contactados por cierre (meta del experimento de precio, 2 de 5) | $3.618.000 | $112.500 | ≈ 32 | 0,8 meses |
| Estrés de conversión | 20 contactados por cierre (más cercano a lo que rindió el correo en frío) | $3.618.000 | $900.000 | ≈ 4,0 | 6,2 meses |
| Churn al doble | churn 8 % (vida de 12,5 meses) | $1.809.000 | $225.000 | ≈ 8,0 | 1,6 meses |
| Precio más bajo | plan Mejor a 2,5 UF ($105.000; margen ≈ 79 %) | $2.086.000 | $225.000 | ≈ 9,3 | 2,7 meses |
| Mezcla de planes | 30 % Bueno, 60 % Mejor, 10 % Óptimo (ARPA 3,75 UF ≈ $157.500) | $3.363.000 | $225.000 | ≈ 15 | 1,7 meses |
| Todo en contra | 20 contactados + churn 8 % + plan Mejor a 2,5 UF | $1.043.000 | $900.000 | ≈ 1,2 | 10,8 meses |

**Dónde se rompe:** con el resto de los supuestos en su valor base, la razón LTV/CAC baja de 3
cuando hacen falta **más de ~27 contactados por cada cierre** (CAC sobre $1.206.000, unas 80 h de
venta por cliente), y baja de 1 sobre ~80 contactados por cierre (CAC sobre $3.618.000). Por
churn, la razón baja de 3 recién con un churn mensual sobre ~21 %. Ningún supuesto por sí solo
rompe el modelo dentro de rangos razonables; solo lo rompe la combinación de conversión baja,
churn alto y precio bajo a la vez.

## Si no cierra

Cuál de las cuatro palancas probarían primero, y qué evidencia haría falta:

- [x] **Canal** con menor CAC (contador, gremio, integración): es la primera palanca, porque el
  correo en frío a casillas genéricas casi no generó reuniones. Probaríamos referidos de los
  propios entrevistados y gremios o asociaciones donde los mandantes exigen documentación a sus
  contratistas. Evidencia: medir contactados por cierre por canal en los primeros pilotos; si el
  correo en frío supera ~27 contactados por cierre, se abandona como canal principal.
- [ ] **Precio o segmento** (tramo mayor, otro cliente): el escenario a 2,5 UF sigue cerrando
  (LTV/CAC ≈ 9,3), así que hay espacio para bajar el precio si el experimento de precio rechaza
  las 4 UF. Evidencia: firmas de intención a cada precio.
- [ ] **Retención** (cobro anual, carga de datos hecha, activación): el cobro anual con ~2 meses
  gratis ya está en `pricing.md`. Evidencia: cuántos pilotos eligen el plan anual al convertir.
- [ ] **Concluir que no hay negocio** en este segmento, con esta tabla como evidencia (nivel 3
  del catálogo, resultado aprobado): no corresponde con los números actuales; solo el escenario
  "todo en contra" queda cerca de 1.

## Tres métricas desde el primer día de la Fase 3

| Métrica | Qué mide exactamente | Cómo se instrumenta en el MVP | Meta para la PEP 2 |
|---|---|---|---|
| Activación | % de cuentas nuevas que, en sus primeros 14 días, crean al menos 1 licitación con requisitos e invitan al menos a 1 proveedor que sube al menos 1 documento | Eventos del registro de auditoría (RF-10 del PRD): creación de licitación, invitación enviada y documento subido, con fecha y cuenta | 60 % de las cuentas piloto |
| Retención | % de cuentas piloto que siguen activas en la semana 4 (al menos 1 revisión o aprobación de documento por semana) | Consulta semanal sobre los eventos de revisión/aprobación del registro de auditoría | 40 % de las cuentas piloto |
| Estrella del norte (la métrica de valor, medida) | Licitaciones activas simultáneas por cuenta (la métrica de cobro de `pricing.md`) | Conteo diario de licitaciones abiertas por cuenta en la base de datos | Al menos la mitad de las cuentas piloto llega al tope de 3 licitaciones activas del piloto |

## Benchmarks citados

Cada benchmark con su fuente, y la advertencia de a qué mercado y etapa corresponde. Un
benchmark no es prueba de viabilidad; es un punto de comparación.

| Dato | Fuente | A quién describe |
|---|---|---|
| Churn mensual "bueno" de 2,5–5 % para SaaS B2B de pymes y mediana empresa; "excelente" bajo 1,5 % | [Lenny's Newsletter, "What is good monthly churn"](https://www.lennysnewsletter.com/p/monthly-churn-benchmarks) (datos de ProfitWell) | SaaS mayormente estadounidenses; "pyme" = menos de 1.000 empleados y menos de US$1.000/mes de pago. Empresas más grandes que una mediana chilena |
| Churn de SaaS para pymes de 3–7 % | [Vena Solutions, "SaaS churn rate"](https://www.venasolutions.com/blog/saas-churn-rate) | Recopilación secundaria; la tabla no deja del todo claro si el rango es mensual o anual |
| LTV/CAC de al menos 3 y payback de CAC menor a 12 meses | [David Skok, "SaaS Metrics 2.0", forEntrepreneurs](https://www.forentrepreneurs.com/saas-metrics-2/) | Regla práctica para SaaS B2B con capital de riesgo en EE.UU.; no es un dato medido para Chile |
| Margen bruto de suscripción ≈ 77 % (2022) y ≈ 78 % (2025, empresas con poco gasto en IA) | [KeyBanc SaaS Survey, resumen en KellBlog](https://kellblog.com/2022/10/30/key-takeaways-from-the-2022-keybanc-saas-metrics-survey/) y [KeyBanc, recursos SaaS](https://www.key.com/businesses-institutions/industry-expertise/library-saas-resources.jsp) | SaaS privados de EE.UU. con decenas de millones de dólares en ingresos; etapa muy posterior a la nuestra |
