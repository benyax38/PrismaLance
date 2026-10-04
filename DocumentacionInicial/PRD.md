# PRD — Product Requirements Document

> Plantilla reutilizable para describir qué producto se está construyendo, para quién, por qué existe, qué alcance tiene y cómo se valida que cumple su objetivo.

## 1. Identificación del producto

| Campo | Descripción |
| --- | --- |
| Nombre del producto | `ComplianceTech` |
| Versión del documento | `v0.1` |
| Fecha | `[03-10-26]` |
| Responsable de producto | `[Nombre / rol]` |
| Responsable técnico | `[Nombre / rol]` |
| Estado | `Borrador / En revisión / Aprobado / Obsoleto` |

## 2. Resumen ejecutivo

Describe el producto en 3 a 5 líneas.

```text
ComplianceTech permite a proveedores de software de RRHH, turnos y control de asistencia resolver el mantenimiento permanente de la normativa laboral chilena mediante una API de validación de cumplimiento con reglas versionadas, eliminando la necesidad de que cada equipo implemente y actualice por su cuenta reglas de jornada, descansos, feriados y horas extra. El resultado es un producto auditable que reduce el riesgo de multas y libera capacidad de desarrollo.
```

## 3. Contexto y problema

### Problema actual

- `Cada software de RRHH en Chile reimplementa las mismas reglas laborales (jornada, descansos, feriados, horas extra) de forma independiente.`

- `La normativa cambia constantemente: la Ley 21.561 tiene un calendario escalonado que reduce la jornada a 44 horas (2024), 42 horas (abril 2026) y 40 horas (abril 2028).`

- `Los dictámenes de la Dirección del Trabajo modifican criterios interpretativos con frecuencia.`

- `Cada cambio normativo obliga a los equipos internos a revisar toda la lógica de sus motores de reglas.`

- `Los errores se descubren cuando la Dirección del Trabajo fiscaliza al cliente final, no antes.`

### Evidencia o señales

- `[Datos, observaciones, entrevistas, procesos manuales, tickets, errores frecuentes]`

### Consecuencia de no resolverlo   

- `[Costo operativo, pérdida de información, mala experiencia, riesgo legal, etc.]`

## 4. Objetivos

### Objetivo principal

- `Proveer un motor de reglas laborales chileno que sea correcto, versionado y auditable, expuesto como API, para que los softwares de RRHH externalicen el mantenimiento normativo`

### Objetivos secundarios

- `[Objetivo secundario 1]`
- `[Objetivo secundario 2]`
- `[Objetivo secundario 3]`

### No objetivos

Todo lo que explícitamente queda fuera para evitar scope creep.

- `[Fuera de alcance 1]`
- `[Fuera de alcance 2]`

## 5. Usuarios objetivo

| Usuario / actor | Necesidad | Nivel de acceso | Frecuencia de uso |
| --- | --- | --- | --- |
| `[Admin]` | `[Administrar el sistema]` | `[ADMIN]` | `[Diaria]` |
| `[Usuario]` | `[Verificar la validez de sus horarios]` | `[USER]` | `[Semanal]` |

## 6. Ficha técnica del producto

| Categoría | Definición |
| --- | --- |
| Tipo de producto | `[SaaS / backoffice / marketplace / sistema interno / app móvil / landing / API / etc.]` |
| Dominio | `[Eventos, educación, salud, finanzas, logística, etc.]` |
| Plataforma | `[HTTP/REST / móvil / escritorio / API / híbrido]` |
| Dispositivos prioritarios | `[Computador de oficina del cliente]` |
| Integraciones | `[Email, pagos, SSO, ERP, CRM, mapas, calendarios, etc.]` |
| Datos sensibles | `Si: Rut,nombres,horarios` |
| Requisitos regulatorios | `Privacidad, auditoría, retención, accesibilidad, Trazabilidad normativa.` |

## 7. Alcance funcional

### Módulos del producto

| Módulo | Propósito | Actor principal | Prioridad |
| --- | --- | --- | --- |
| `Autenticación` | `[Qué resuelve]` | `[Actor]` | `MVP / Fase 2 / Futuro` |
| `[Módulo 2]` | `[Qué resuelve]` | `[Actor]` | `MVP / Fase 2 / Futuro` |

### Requerimientos funcionales

Usa IDs estables. No reutilices IDs eliminados.

| ID | Módulo | Requerimiento | Prioridad | Estado |
| --- | --- | --- | --- | --- |
| RF01 | `[Módulo]` | El sistema debe `[acción verificable]`. | `Must / Should / Could` | `Pendiente` |
| RF02 | `[Módulo]` | El sistema debe `[acción verificable]`. | `Must / Should / Could` | `Pendiente` |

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
