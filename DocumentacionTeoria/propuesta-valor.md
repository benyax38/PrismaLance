# Propuesta de valor — Grupo 2 — Desafío: TenderSecure (Trazabilidad documental de licitaciones)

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
| Decide | Gerente de Área / Gerente Comercial / Directorio | [E-02] (Telecomunicaciones/Datacenters) |
| Usa | Responsable Técnica de Licitaciones / Analista de Compras | [E-03] (Servicios), [E-04] (Hospital/CRS) |
| Paga | Gerencia de Finanzas / Administración | [H] |
| Recomienda | Encargado de Cumplimiento / Área Jurídica o Legal | [E-04] (Hospital/CRS) |

## Perfil del cliente — Gerente de Área (El que decide)

Ordenen cada lista de más a menos importante. Las tres primeras de cada una son las que importan.

### Trabajos (lo que intenta lograr, sin nombrar su producto)

1. (Funcional/Riesgo) Mitigar el riesgo de contratar proveedores con problemas legales, demandas o representantes no vigentes [E-02, E-04].
2. (Social/Funcional) Reportar al directorio el estado de los proveedores con evidencia fidedigna y auditable [E-02].
3. (Funcional) Asegurar el cumplimiento de normativas de privacidad y tratamiento de datos (Ley 21.719, ISO 27001) [E-02].

### Frustraciones (resultados no deseados, obstáculos, riesgos; con cifra o ejemplo)

1. Descubrir tarde (ej. después de 15 años) que el representante legal o la estructura tributaria de un contratista clave cambió sin previo aviso [E-02].
2. Vulnerabilidad de la información: que cualquier persona interna pueda alterar un archivo o correo y hacerlo pasar por válido ante una auditoría [E-02].
3. Costos legales y operativos (ej. multas) por adjudicar a un proveedor que en realidad no cumplía con los requisitos legales o técnicos [E-04].

### Alegrías (requeridas, esperadas, deseadas, inesperadas)

1. Un registro de autenticación que funcione como "sello de legalidad" frente al directorio (trazabilidad inmutable) [E-02].
2. Reportes discretos (mensuales/bimensuales) de cambios en los proveedores, sin necesidad de saturar sistemas externos en tiempo real [E-02].
3. Un producto "transversal y movible", idealmente con despliegue en infraestructura segura (Datacenter propio) [E-02].

## Perfil del cliente — Responsable Técnica de Licitaciones (El que usa)

### Trabajos (lo que intenta lograr, sin nombrar su producto)

1. (Funcional) Recopilar, exigir y verificar el 100% de la documentación técnica y legal de un oferente antes de iniciar un proceso ("Día Cero") [E-03, E-04].
2. (Funcional) Coordinar las revisiones técnicas, financieras y legales con las diferentes unidades de la empresa [E-04].
3. (Funcional) Mantener el control de los plazos críticos (ej. cierre de foros, adjudicaciones) [E-04].

### Frustraciones (resultados no deseados, obstáculos, riesgos; con cifra o ejemplo)

1. Tener a un profesional (ej. ejecutiva de contratos) perdiendo tiempo "persiguiendo" a otras áreas y proveedores por correo electrónico para que cumplan los plazos [E-04].
2. Depender de carpetas compartidas (Drive) y archivos dispersos donde se pierde el historial de modificaciones [E-01, E-04].
3. Tener que ingresar manualmente a portales externos (ej. Mercado Público) solo para verificar los plazos de su propia licitación [E-04].

### Alegrías (requeridas, esperadas, deseadas, inesperadas)

1. Alertas automáticas hacia las unidades internas y oferentes sobre vencimientos y tareas pendientes [E-03, E-04].
2. Plantillas precargadas con los requisitos documentales exactos para diferentes tipos de licitación, evitando el trabajo repetitivo [E-03, E-04].
3. Que el oferente asuma la carga de subir su propia documentación en un portal centralizado, en lugar de recibir docenas de correos [E-03].

## Mapa de valor

### Productos y servicios

- Plataforma web SaaS de Trazabilidad Documental y Gestión de Licitaciones (Bóveda centralizada).
- Portal de auto-atención para proveedores/oferentes.
- Sistema de notificaciones automáticas (con dominio confiable/enmascarado para evitar *phishing*).
- Gestor de plantillas de requisitos documentales por tipo de licitación.

### Aliviadores de frustraciones

| Aliviador | Frustración que alivia (número de la lista) |
|---|---|
| Log de auditoría inmutable (historial cronológico por usuario y acción) | Decide: #2 / Usa: #2 |
| Barrera de "Día Cero" (el sistema bloquea el avance si falta un documento exigido) | Decide: #1 / Usa: #1 |
| Tablero unificado con plazos y fechas críticas visible sin salir del sistema | Usa: #3 |

### Creadores de alegrías

| Creador | Alegría que produce (número de la lista) |
|---|---|
| Motor de alertas/recordatorios programables para unidades internas y proveedores | Usa: #1 |
| Administrador de plantillas de licitaciones reutilizables | Usa: #2 |
| Reportes exportables y certificados de trazabilidad para presentación a directorio | Decide: #1 |

## Encaje

- **Lo que sí atendemos:** La centralización del expediente, la trazabilidad estricta (historial inmutable), el control de plazos (alertas), y la exigencia de requisitos completos desde el "Día Cero".
- **Lo que dejamos fuera a propósito, y por qué:** La validación *automática* de la veracidad de los documentos (falsificaciones, cruce con Superintendencia de Salud o SII en tiempo real). Lo dejamos fuera porque los clientes confirmaron que esto es técnica/legalmente inviable, los portales del Estado bloquean el scraping, y siempre requerirá revisión humana experta (área jurídica).
- **Cuántas de las tres primeras de cada lista son `[H]`:** trabajos 0, frustraciones 0, alegrías 0 (todo está cubierto por E-02, E-03 y E-04).
- **La `[H]` más importante:** El actor que paga (Gerencia de Finanzas) y su disposición real a financiar esta herramienta si los costos superan el sueldo del recurso humano que actualmente hace la labor manual. ¿Cómo verificarla? En futuras entrevistas consultando directamente por presupuesto a un área administrativa.

## Frente a la competencia

| Criterio | La alternativa de hoy | Nosotros | Acción (eliminar / reducir / incrementar / crear) |
|---|---|---|---|
| **Seguimiento de plazos** | Ejecutivo persiguiendo por correo electrónico | Alertas automáticas programables para todo el equipo | Crear |
| **Control de versiones** | Google Drive / Carpetas físicas (se borra o pierde) | Historial inmutable vinculado a un usuario | Incrementar |
| **Ingreso de requisitos** | Digitación manual por licitación | Administrador de plantillas reutilizables | Crear |
| **Verificación "Día Cero"** | Revisión manual tardía (se enteran a mitad de proceso) | Bloqueo de inicio hasta cargar el 100% de los documentos | Crear |
| **Carga operativa** | El mandante recopila y ordena todo | El proveedor sube sus propios archivos al portal | Reducir |

## La frase

**Para** empresas mandantes y áreas técnicas de compras **que** necesitan asegurar el cumplimiento documental de sus proveedores sin perder de vista los plazos legales, **nuestro producto es** un sistema de trazabilidad y expediente digital **que** garantiza que ningún contratista inicie un trabajo sin el 100% de los respaldos verificados y auditables. **A diferencia de** la gestión manual mediante Google Drive y la persecución de proveedores por correo electrónico, **TenderSecure automatiza los recordatorios y mantiene un historial inmutable de cada archivo para presentar evidencia legítima ante fiscalizadores y directorios.**
