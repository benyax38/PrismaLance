# Propuesta de valor — Grupo 2 — Desafío: TenderSecure (Trazabilidad documental de licitaciones)

Se empieza en la clase 10 (jueves 22 de octubre) con el ejercicio del perfil del cliente, y se entrega en el repositorio para el martes 27. Es la base del 10 % de la PEP 1 (propuesta de valor y definición del problema).

**Regla:** primero el perfil del cliente, con lo que escucharon. Después el mapa de valor. Cada elemento lleva su fuente: el código de la entrevista (`[E-07]`, `[E-07, E-12]`) o `[H]` si es hipótesis de ustedes.

### Actores

En B2B quien usa, quien decide, quien paga y quien recomienda suelen ser personas distintas. Hagan un perfil por actor, empezando por el que decide.

| Actor          | Rol y sector                                                                            | ¿Hablamos con alguien así? (E-NN)                                                    |
| :------------- | :-------------------------------------------------------------------------------------- | :----------------------------------------------------------------------------------- |
| **Decide**     | Gerente de Área Técnica / Gerente Comercial                                             | `[E-02]` (Corredora de Seguros)                                                      |
| **Usa**        | Responsable Técnica de Licitaciones / Analista de Infraestructura / Asistente Comercial | `[E-01]` (Infraestructura), `[E-03]` (Corredora de Seguros), `[E-04]` (Hospital/CRS) |
| **Paga**       | Gerencia de Finanzas / Administración                                                   | `[H]`                                                                                |
| **Recomienda** | Encargado de Cumplimiento / Área Jurídica o Legal                                       | `[E-04]` (Hospital/CRS)                                                              |

### Perfil del cliente — Gerente de Área (El que decide)

_Ordenen cada lista de más a menos importante. Las tres primeras de cada una son las que importan._

**Trabajos (lo que intenta lograr, sin nombrar su producto)**

1. (Funcional/Riesgo) Mitigar el riesgo legal y operativo de contratar proveedores con respaldos vencidos o estructuras societarias irregulares `[E-02, E-04]`.
2. (Social/Funcional) Reportar al directorio el estado de los proveedores con evidencia fidedigna y auditable `[E-02]`.
3. (Funcional) Asegurar el cumplimiento de normativas de privacidad y tratamiento de datos (Ley 21.719, compliance) `[E-02]`.

**Frustraciones (resultados no deseados, obstáculos, riesgos; con cifra o ejemplo)**

1. Adjudicar a un proveedor que presenta problemas legales o técnicos de los que se enteran a mitad del proceso, cuando ya es tarde `[E-02, E-04]`.
2. Vulnerabilidad de la información: pérdida del control de versiones y el riesgo de que cualquier persona interna pueda alterar un archivo o correo para hacerlo pasar por válido `[E-01, E-02]`.
3. El riesgo de sufrir bloqueos de IP en la infraestructura tecnológica por intentar automatizar extracciones de datos (scraping) desde portales del Estado `[E-02]`.

**Alegrías (requeridas, esperadas, deseadas, inesperadas)**

1. Obtener un expediente que funcione como "sello de legalidad" irrefutable frente a directorios y entidades fiscalizadoras `[E-02, E-04]`.
2. Contar con un registro de auditoría inmutable (saber exactamente quién, qué y cuándo modificó un archivo) `[E-02]`.
3. Trazabilidad discreta aportada por los propios usuarios y un despliegue seguro, sin necesidad de saturar sistemas externos `[E-02]`.

### Perfil del cliente — Responsable Técnica de Licitaciones / Evaluador (El que usa)

**Trabajos (lo que intenta lograr, sin nombrar su producto)**

1. (Funcional) Recopilar y asegurar que los oferentes cumplan con toda la documentación técnica y legal requerida antes de adjudicar un contrato `[E-03, E-04]`.
2. (Funcional) Coordinar las revisiones documentales (técnicas, financieras y legales) con las diferentes unidades internas `[E-04]`.
3. (Funcional) Mantener un dominio completo del proceso y el control de los plazos legales o fechas críticas `[E-03, E-04]`.

**Frustraciones (resultados no deseados, obstáculos, riesgos; con cifra o ejemplo)**

1. La constante fragmentación del proceso: la información suele quedar dispersa entre carpetas compartidas, archivos digitales sueltos e incluso documentos físicos `[E-01, E-04]`.
2. Evaluar a un proveedor con documentación incompleta o flexible, lo que representa un riesgo inaceptable para el proceso `[E-03, E-04]`.
3. Perder tiempo valioso persiguiendo a proveedores y otras áreas por correo electrónico para que cumplan los plazos `[E-03, E-04]`.

**Alegrías (requeridas, esperadas, deseadas, inesperadas)**

1. Alertas tempranas y recordatorios automatizados confiables para evitar atrasos `[E-03, E-04]`.
2. Contar con plantillas preestablecidas que estandarizan los requisitos documentales según el tipo de proceso licitatorio `[E-03]`.
3. Que el oferente asuma la carga de subir su propia documentación en un portal de autoatención, con una barrera estricta que exija la carga total ("Día Cero") `[E-03, E-04]`.

### Mapa de valor

**Productos y servicios**

- Plataforma SaaS de Trazabilidad Documental y bóveda digital centralizada.
- Portal de autoatención para proveedores/oferentes.
- Sistema de notificaciones automáticas (utilizando dominios de correo confiables para evitar filtros de _phishing_ corporativos) `[E-03]`.
- Gestor de plantillas de requisitos documentales por tipo de licitación `[E-03]`.

**Aliviadores de frustraciones**
| Aliviador | Frustración que alivia (número de la lista) |
| :--- | :--- |
| **Expediente único inmutable:** Elimina el caos de la información dispersa y vulnerabilidades de alteración. | Decide: #2 / Usa: #1 |
| **Control de inicio estricto ("Día Cero"):** El sistema bloquea el avance hacia la revisión interna si falta un documento exigido. | Decide: #1 / Usa: #2 |
| **Tablero unificado (Dashboard):** Visualización de plazos y estados sin salir del sistema. | Usa: #3 |

**Creadores de alegrías**
| Creador | Alegría que produce (número de la lista) |
| :--- | :--- |
| **Registro de auditoría inmutable:** Detalla quién, qué y cuándo modificó un archivo, sirviendo como evidencia legítima. | Decide: #1, #2 |
| **Motor de alertas proactivas:** Recordatorios programables para unidades internas y proveedores. | Usa: #1 |
| **Administrador de plantillas:** Estandariza los requisitos reutilizables de cada licitación. | Usa: #2 |

### Encaje

- **Lo que sí atendemos:** La centralización del expediente en una bóveda digital, la trazabilidad estricta (historial de auditoría inmutable), el control de plazos mediante un motor de alertas (con dominios seguros), y la exigencia de cumplimiento total de documentos desde el inicio ("Día Cero").
- **Lo que dejamos fuera a propósito, y por qué:** La validación legal automática de la veracidad de los documentos mediante conexión directa con entidades públicas (SII, Superintendencia, etc.). Se deja fuera porque las entrevistas confirmaron que esta vía es inviable por los bloqueos técnicos a la extracción de datos (_scraping_) en portales del Estado `[E-02]` y porque siempre se requerirá una revisión humana experta por parte del área jurídica o técnica `[E-04]`. También quedan excluidas la transacción económica y la firma electrónica.
- **Cuántas de las tres primeras de cada lista son `[H]`:** Trabajos 0, frustraciones 0, alegrías 0 (todo está cubierto por E-01, E-02, E-03 y E-04).
- **La `[H]` más importante:** El actor que paga (Gerencia de Finanzas) y su disposición real a financiar esta herramienta como SaaS frente a los costos ocultos de mantener personal haciendo la labor manual. ¿Cómo verificarla? En la próxima iteración, buscando entrevistas directamente con tomadores de decisión financiera.

### Frente a la competencia

| Criterio                  | La alternativa de hoy                                                        | Nosotros                                                               | Acción (eliminar / reducir / incrementar / crear) |
| :------------------------ | :--------------------------------------------------------------------------- | :--------------------------------------------------------------------- | :------------------------------------------------ |
| **Seguimiento de plazos** | Ejecutivo persiguiendo proveedores por correo electrónico                    | Alertas automáticas proactivas con dominios confiables                 | **Crear**                                         |
| **Control de versiones**  | Google Drive / Correos / Carpetas físicas (información dispersa y alterable) | Historial de auditoría inmutable vinculado a cada acción de un usuario | **Incrementar**                                   |
| **Ingreso de requisitos** | Digitación manual licitación por licitación                                  | Administrador de plantillas preconfiguradas y reutilizables            | **Crear**                                         |
| **Verificación inicial**  | Revisión manual tardía (evalúan al proveedor con documentos incompletos)     | Bloqueo de inicio ("Día Cero") hasta cargar el 100% de los archivos    | **Crear**                                         |
| **Carga operativa**       | El mandante recopila, persigue y ordena todos los archivos                   | El oferente sube sus propios archivos a un portal de autoatención      | **Reducir**                                       |

### La frase

> _"Para empresas mandantes y áreas técnicas de compras que necesitan asegurar el cumplimiento documental de sus proveedores sin perder de vista los plazos legales, nuestro producto es un sistema de trazabilidad y expediente digital que garantiza que ningún contratista inicie un trabajo sin los respaldos verificados y auditables. A diferencia de la gestión manual mediante carpetas compartidas y la persecución de proveedores por correo electrónico, TenderSecure automatiza los recordatorios y mantiene un historial claro de cada archivo para presentar evidencia ante fiscalizadores y directorios."_
