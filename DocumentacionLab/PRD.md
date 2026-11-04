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
TenderSecure es una plataforma SaaS B2B que centraliza el ciclo de vida documental y la trazabilidad de postulaciones a licitaciones privadas. Proporciona a las empresas proveedoras una bóveda inteligente (Smart Vault) para estandarizar, vigilar y reutilizar documentación recurrente (F29, balances, poderes notariales y certificados de RRHH/deuda), junto con una bitácora auditada de firmas digitales y un tablero colaborativo bidireccional que transparenta recepciones, aperturas y decisiones entre convocantes y oferentes.
```

## 3. Contexto y problema

### Problema actual

- `Se pierde mucho tiempo en crear la trazibilidad para auditorias de licitaciones.`

- `Debido a entrada en vigencia del reglamento de la ley N° 21.634 VER.`

- `Dispersión crítica de fuentes documentales: Participar en una licitación conlleva a manejar muchos documentos, que muchas veces estan dispersos, haciendo mucho más lento el proceso, pues no se encuentran en un mismo lugar.`

- `Al rotar el personal comercial/legal, se pierde el historial de ofertas pasadas, precios cotizados y feedback de por qué se perdió una licitación anterior.`

- `El control se lleva en planillas descentralizadas que no se actualizan en tiempo real.`

- `Fechas críticas (como foros de preguntas, entrega de garantías o cierres) se pasan por alto debido a la falta de alertas centralizadas.`

- `No hay claridad sobre quién modificó un documento técnico o financiero de la propuesta, o qué versión es la final.`

### Evidencia o señales

- `[Datos, observaciones, entrevistas, procesos manuales, tickets, errores frecuentes]`
Entrevistas con asistentes comerciales y áreas legales que reportan demoras de 2 a 3 semanas solo recopilando certificados internos y externos.

### Consecuencia de no resolverlo   

- `[Costo operativo, pérdida de información, mala experiencia, riesgo legal, etc.]`
Ofertas descalificadas por certificados vencidos o poderes notariales no vigentes.

## 4. Objetivos

### Objetivo principal

- `Centralizar y estandarizar la preparación, firma, envío y trazabilidad de ofertas licitatorias en una plataforma compartida, garantizando una bitácora auditable de accesos y estados para oferentes y convocantes.`

### Objetivos secundarios (BORRADOR)

- `[Mostrar plazos de solicitudes]`
- `[Cotizar entre distintos proveedores]`
- `[Mostrar los flujos de acciones]`
- `[Generador de reportes]`
- `[Posibilidad imprimir documentos]`

### No objetivos

Todo lo que explícitamente queda fuera para evitar scope creep.

- `[Scraping automatizado no autorizado de portales gubernamentales o Dicom (la carga e integración se apoya en carga manual asistida y APIs oficiales autorizadas).]`
- `[Fuera de alcance 2]`

## 5. Usuarios objetivo

| Usuario / actor | Necesidad | Nivel de acceso | Frecuencia de uso |
| --- | --- | --- | --- |
| `[Admin]` | `[Administrar el sistema]` | `[ADMIN]` | `[Diaria]` |
| `[Usuario]` | `[Verificar la validez de sus horarios]` | `[USER]` | `[Semanal]` |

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
| Requisitos regulatorios | `Ley 19.799 (Firma Electrónica), Ley de Protección de Datos Personales, estándares de auditoría ISO 27001` |

## 7. Alcance funcional

### Módulos del producto

| Módulo | Propósito | Actor principal | Prioridad |
| --- | --- | --- | --- |
| `Autenticación` | `[Qué resuelve]` | `[Actor]` | `MVP / Fase 2 / Futuro` |
| `[Módulo 2]` | `[Qué resuelve]` | `[Actor]` | `MVP / Fase 2 / Futuro` |

| `Gestión de Licitaciones` | `Crear, editar y visualizar el embudo/estado de las licitaciones.` | `Todos` | `MVP` |
| `Trazabilidad (Logs)` | `Registrar automáticamente cada cambio de estado y actualización documental con marca de tiempo y usuario.` | `Admin` | `MVP` |
| `Alertas` | `Notificar vía email sobre fechas de vencimiento inminentes.` | `Todos` | `Fase 2` |

### Requerimientos funcionales

Usa IDs estables. No reutilices IDs eliminados. 

| ID | Módulo | Requerimiento | Prioridad | Estado |
| --- | --- | --- | --- | --- |
| RF01 | `[Licitaciones]` | El sistema debe permitir a una empresa crear una licitación con requisitos tabulados y plazos de entrega estrictos.` | `Must ` | `Pendiente` |
| RF02 | `[Trazabilidad]` | El sistema debe registrar un evento inmutable con hash SHA-256 cuando la Empresa A visualice o descargue una oferta de la Empresa B. | `Must` | `Pendiente` |

### Detalle por requerimiento

#### RF01 — `[Nombre del requerimiento]`

**Descripción:**  
`[Explica qué debe ocurrir y por qué.]`

**Actores:**  
`[Actor primario, actores secundarios]`

**Precondiciones:**

- `[Condición previa 1]`
- `[Condición previa 2]`

**Flujo principal:**

1. `[Paso 1]`
2. `[Paso 2]`
3. `[Paso 3]`

**Flujos alternativos / errores:**

- `[Caso alternativo 1]`
- `[Caso alternativo 2]`

**Criterios de aceptación BDD:**

- **Dado** `[contexto]`, **cuando** `[acción]`, **entonces** `[resultado observable]`.
- **Dado** `[contexto de error]`, **cuando** `[acción inválida]`, **entonces** `[rechazo esperado]`.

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

- `[Función imprescindible 1]`
- `[Función imprescindible 2]`
- `[Función imprescindible 3]`

### Diferido

- `[Función no crítica 1]`
- `[Función no crítica 2]`

### Descartado

- `[Función descartada 1]`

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
