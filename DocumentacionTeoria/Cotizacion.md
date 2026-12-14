# Cotización — Nube y pasarela de pago

Precios públicos consultados el 14 de diciembre de 2026 para estimar el **costo de servir** de
`DocumentacionTeoria/unit-economics.md`. No son cotizaciones formales de un ejecutivo: son tarifas
publicadas o de referencia, y cada una lleva su fuente. Todos los montos son mensuales.

## Valores de conversión (confirmados)

| Indicador | Valor al 14-12-2026 | Fuente | Uso en este archivo |
|---|---|---|---|
| Dólar observado | $1.031,20 | Banco Central de Chile | Conversión de los precios en US$ |
| UF | $41.542 | calculadora-uf.cl (Banco Central informó $41.474 el 5-12) | Referencia. Los montos en pesos del plan siguen con 1 UF ≈ $42.000, el valor de `unit-economics.md` (≈ 1 % más alto) |

## Pasarela de pago

Cobro de la suscripción mensual del plan Mejor (4 UF ≈ $168.000). Las comisiones se publican sin
IVA; la columna "Con IVA" suma el 19 %.

| Opción | Comisión | Con IVA | Sobre $168.000 | Fuente y confianza |
|---|---|---|---|---|
| **Transbank (Webpay / Oneclick), tarjeta de crédito** | 2,29 % + IVA | ≈ 2,73 % | **≈ $4.600** | Tarifa para comercios nuevos desde el 1-9-2026, citada por varias guías a partir de la página de tarifas de Transbank. Media: no se leyó la página oficial |
| Transbank, débito o prepago | 1,49 % + IVA | ≈ 1,77 % | ≈ $3.000 | Igual que la anterior |
| Flow, tarjeta, abono al 3.er día hábil | 2,89 % + IVA | ≈ 3,44 % | ≈ $5.800 | Guía oficial de Flow. Alta |
| Flow, tarjeta, abono al día hábil siguiente | 3,19 % + IVA | ≈ 3,80 % | ≈ $6.400 | Guía oficial de Flow. Alta |
| Flow, transferencia (Khipu / Etpay) | 0,99 % + IVA + $100 por transacción | ≈ 1,18 % + $100 | ≈ $2.100 | Guía oficial de Flow. Alta |
| Mercado Pago (Checkout Pro), crédito, liberación a 14 días | ≈ 2,99 % + IVA | ≈ 3,56 % | ≈ $6.000 | Blogs de comparación; las cifras no coinciden entre sí (3,19 %–3,99 % con liberación inmediata). Baja. Mercado Pago no publica una tarifa de suscripciones |

**Conclusión:** la opción más barata con tarjeta es Transbank directo (≈ 2,7 % con IVA); Flow cuesta
más, pero reúne varios medios de pago en un solo contrato. El 3,5 % que usa `unit-economics.md`
queda por encima de todas las opciones con tarjeta, así que es conservador. Si el cliente paga
por transferencia contra factura, lo común en B2B, la comisión baja a ~1,2 % con Flow.

## Nube

Según `DocumentacionLab/Architecture.md`: un VPS con Docker Compose donde corren el backend en Go,
el frontend y PostgreSQL como contenedor (sin base de datos gestionada), y los documentos en
Cloudflare R2.

| Componente | Precio (US$) | Precio (CLP) | Fuente |
|---|---|---|---|
| Servidor básico (Droplet de DigitalOcean) de 2 GB RAM y 1 vCPU, con PostgreSQL en contenedor | 12,0 | ≈ $12.400 | vpsbenchmarks, Capterra |
| Respaldos semanales del servidor (20 % de su precio) | 2,4 | ≈ $2.500 | DigitalOcean |
| Cloudflare R2 (documentos) | 0 mientras se use menos de 10 GB | $0 | Cloudflare R2 (capa gratuita) |
| **Total** | **≈ 14,4** | **≈ $14.800** | |

### ¿Alcanza un servidor de 2 GB?

Estimación de memoria para el MVP (no medida):

| Proceso | Memoria aproximada |
|---|---|
| PostgreSQL (con `shared_buffers` de 512 MB) | ≈ 700 MB |
| Backend en Go (incluye los workers de River) | ≈ 100–200 MB |
| Frontend (archivos estáticos servidos por un contenedor liviano) | ≈ 50 MB |
| Sistema operativo y Docker | ≈ 300 MB |
| **Total** | **≈ 1,2–1,3 GB de 2 GB** |

**Decisión:** se parte con el servidor de 2 GB, con memoria swap activada, porque alcanza con
margen para la escala del MVP (pocos clientes y pocas solicitudes simultáneas). Si el uso de
memoria pasa del 80 % de forma sostenida, se agranda el mismo servidor al de **4 GB y 2 vCPU por
US$24/mes** (≈ $24.700; con respaldos, ≈ US$28,8 ≈ $29.700) sin migrar datos. Ese cambio no
mueve la conclusión de `unit-economics.md`.

### Cloudflare R2

| Concepto | Capa gratuita mensual | Precio sobre la capa gratuita |
|---|---|---|
| Almacenamiento (Standard) | 10 GB-mes | US$0,015 por GB-mes |
| Operaciones clase A (escrituras, copias, listados) | 1 millón | US$4,50 por millón |
| Operaciones clase B (lecturas) | 10 millones | US$0,36 por millón |
| Salida de datos (descargas) | Sin costo | Sin costo |

Estimación de uso `[H]`: un cliente mediano con ~10 licitaciones, ~10 proveedores por licitación
y ~15 documentos de ~1 MB cada uno acumula ~1,5 GB por ciclo. Con 4 clientes, el primer año queda
cerca de la capa gratuita; incluso con 100 GB guardados, R2 costaría ≈ US$1,35/mes. Las
operaciones (subidas, copias de `staging/` a `vault/` y descargas) quedan muy por debajo de los
límites gratuitos.

Advertencia: la arquitectura usa R2 también en local y test (un bucket por ambiente). Todos
comparten la misma capa gratuita de la cuenta, así que conviene borrar los objetos de prueba (el
prefijo `staging/` y los buckets de test no deben tener *bucket lock*).

### Dónde guarda R2 los datos

- Por defecto, R2 crea el bucket en la región disponible más cercana a quien lo crea. Las
  regiones sugeribles (*location hints*) son zonas amplias (Norteamérica, Europa, Asia-Pacífico,
  Oceanía); **no hay una región en Sudamérica**, así que los documentos quedarían fuera de Chile.
- R2 permite fijar una jurisdicción (UE, EE.UU. o FedRAMP) que garantiza dónde se guardan y
  procesan los datos; se elige al crear el bucket y no se puede cambiar después.
- **Implicancia legal:** los documentos de proveedores incluyen datos personales, y la nueva Ley
  de Protección de Datos Personales (Ley 21.719, que entra en vigencia en diciembre de 2026, como
  advirtió E-01) regula la transferencia internacional de datos. Guardarlos fuera de Chile no
  está prohibido por eso, pero exige revisar qué garantías pide la ley (por ejemplo, contratos con
  el proveedor) antes de operar con clientes reales. Queda como `[H]` legal, no técnico.
- **Decisión técnica:** crear los buckets con la jurisdicción `us` (EE.UU.), para que la ubicación
  quede fija y documentada en vez de depender de la región automática.

### La nube es un costo fijo, no por cliente

El mismo servidor atiende a varios clientes, así que el costo por cliente depende de cuántos haya
(servidor de 2 GB con respaldos, ≈ $14.800/mes):

| Clientes activos | Nube por cliente al mes |
|---|---|
| 2 | ≈ $7.400 |
| 4 | ≈ $3.700 |
| 10 | ≈ $1.500 |

## Resumen para el costo de servir

| Componente | Valor por cliente al mes | Origen |
|---|---|---|
| Nube prorrateada (4 clientes) | ≈ $3.700 | esta cotización |
| Pasarela (Transbank, tarjeta de crédito, ≈ 2,7 %) | ≈ $4.600 | esta cotización |
| Soporte (1 h × $15.000) | $15.000 | `[H]` |
| **Total** | **≈ $23.300** | |

`unit-economics.md` usa ≈ $30.900 (nube $10.000 y pasarela 3,5 %), así que sus números quedan del
lado conservador. Por decisión del equipo, por ahora se mantienen sin cambios.

## Pendiente

Las cotizaciones quedan confirmadas con fuentes públicas. Lo único que no se puede cerrar desde
fuentes públicas:

- La tarifa de suscripciones de Mercado Pago: solo la entrega un ejecutivo comercial.
- La tarifa de Transbank se tomó de guías que citan la página oficial; leer
  publico.transbank.cl/tarifas al contratar.
- La revisión legal de la transferencia internacional de datos (Ley 21.719) antes de tener
  clientes reales.

## Fuentes

- [Banco Central de Chile — dólar observado](https://si3.bcentral.cl/Bdemovil/BDE/Series/MOV_ID_TC1?nombreItem=D%C3%B3lar+observado+&nombrePadre=Indicadores+diarios&parametroMenu=IndicadoresDiarios&idMenuTree=MI_TC1)
- [Calculadora UF — 14-12-2026](https://calculadora-uf.cl/?fecha=2026-12-14)
- [Emol — UF supera los $42 mil](https://www.emol.com/noticias/Economia/2026/12/07/1219274/uf-42-mil.html)
- [Vender con tarjeta — comisión de Transbank 2026](https://vendercontarjeta.cl/transbank/)
- [Comocobro — Transbank 2026](https://comocobro.cl/medios-de-pago/transbank)
- [Digitalízame — comisiones de Transbank, Mercado Pago y Flow](https://digitalizame.cl/comisiones-pasarelas-de-pago-chile/)
- [Flow — guía de transferencias bancarias (tarifas oficiales)](https://web.flow.cl/Guía%20de%20transferencias%20bancarias%20con%20Flow.pdf)
- [Flow — manual de suscripciones](https://web.flow.cl/manual-suscripciones-flowpagos.pdf)
- [Comocobro — Mercado Pago 2026](https://comocobro.cl/medios-de-pago/mercado-pago)
- [Codilogia — Webpay, Mercado Pago y Flow 2026](https://codilogia.cl/blog/pasarelas-pago-chile-webpay-mercadopago-flow-2026)
- [DigitalOcean — precios de Droplets](https://digitalocean.com/pricing/droplets)
- [vpsbenchmarks — DigitalOcean Basic 2GB](https://www.vpsbenchmarks.com/hosters/digitalocean/plans/std_2gb_1core)
- [vpsbenchmarks — DigitalOcean Basic 4GB](https://www.vpsbenchmarks.com/hosters/digitalocean/plans/std_4gb_2cores)
- [Capterra — DigitalOcean pricing](https://www.capterra.com/p/205055/DigitalOcean/pricing/)
- [Cloudflare R2 — pricing](https://developers.cloudflare.com/r2/pricing/)
- [Cloudflare R2 — data location](https://developers.cloudflare.com/r2/reference/data-location/)
- [Cloudflare R2 — jurisdicción US](https://developers.cloudflare.com/changelog/post/2026-08-17-r2-us-jurisdiction/)
- [Cloudflare R2 — bucket locks](https://developers.cloudflare.com/r2/buckets/bucket-locks/)
- [Cloudflare R2 — presigned URLs](https://developers.cloudflare.com/r2/api/s3/presigned-urls/)
