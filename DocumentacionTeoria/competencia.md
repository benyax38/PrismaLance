# Competencia — Grupo 2 — Desafío: TenderSecure

Cómo resuelve hoy el cliente el problema, y contra qué va a competir el producto.
Se construye en la clase 05 (martes 6 de octubre) y se actualiza con lo que digan las entrevistas.

**Regla:** cada fila lleva un link que alguien del equipo abrió y leyó. Sin link, no entra.

## Alternativas

| Alternativa | Tipo | Para quién | Precio | Qué promete | De qué se quejan sus clientes | Cómo llega al cliente | Fuente (link) | Verificó |
|---|---|---|---|---|---|---|---|---|
| **Lo que hacen hoy:** Google Drive / Carpetas físicas, cajones y planillas Excel | Lo que hacen hoy | Mandantes que validan proveedores y equipos que postulan a licitaciones [E-02, E-03, E-04] | Suscripción Office/Google + costo en horas-hombre | Flexibilidad y almacenamiento inmediato de archivos | Proceso calificado como "súper arcaico" [E-04]; pérdida total de trazabilidad e historial cuando el analista que armaba la oferta renuncia o se va [E-02]; documentos sueltos sin control de versiones [E-02, E-04] | Operación interna habitual | [Google Drive](https://workspace.google.com/intl/es-419/products/drive/) / [Microsoft Excel](https://www.microsoft.com/es-cl/microsoft-365/excel) | Fernando / José |
| **Lo que hacen hoy (Gestión documental fragmentada):** Descarga manual en SII, PreviRed, Inspección del Trabajo y Dicom | Lo que hacen hoy / Indirecto | Analistas que reúnen antecedentes y mandantes que los exigen [E-02, E-03, E-04] | Costo de certificados + alto costo en horas-hombre | Obtención de certificados oficiales de cada institución | Es un "cacho" monumental reunir antecedentes porque están en portales completamente separados; PreviRed exige autorización de RRHH y Dicom cobra por certificado o licencia [E-02]; riesgo de falsificación que obliga a revisión humana manual [E-04] | Portales de servicios públicos y reguladores | [SII](https://homer.sii.cl/) / [PreviRed](https://www.previred.com/) / [Dirección del Trabajo](https://www.dt.gob.cl/) | Fernando / Martín |
| **FlowTrack** | Directo | Organismos públicos y organizaciones que gestionan expedientes y procesos | Cotizar | Expedientes digitales, responsables, plazos, historial e integración con Mercado Público | Enfocado en la gestión administrativa interna del organismo público; no resuelve la recolección, control de vencimientos a 365 días ni el repositorio unificado de proveedores [E-03] | Demo comercial y venta directa | [FlowTrack](https://flowtrack.cl/) | Fernando |
| **Licitamos.cl** | Directo | Empresas compradoras que gestionan licitaciones privadas | Cotizar | Licitaciones online, evaluación de ofertas, informes y trazabilidad de la puja | Se centra en recibir ofertas comerciales de grandes compradores (ej. Agrosuper, Walmart), pero no ofrece un repositorio vivo con control de vencimiento documental ni bitácoras inmutables con hash encadenado [E-02, E-03] | Plataforma comercial y contacto directo | [Licitamos.cl](https://licitamos.cl/compradores/) | Martín |
| **Wherex** | Directo / Indirecto | Empresas con procesos de abastecimiento y compras empresariales complejas | Cotizar | Licitaciones, comparación de ofertas e integración bidireccional con ERP | Sistema corporativo pesado enfocado en la transacción; no asiste en la gestión experta de certificaciones técnicas de salud o áreas operativas ni en el control de vigencia de poderes notariales [E-04] | Venta empresarial e integraciones ERP | [Integraciones Wherex](https://wherex.com/integraciones/) | Martín |
| **Artikos** | Directo | Empresas que buscan digitalizar compras, licitaciones y registro de proveedores | Cotizar | Solicitudes de compra, cotizaciones, evaluación y órdenes de compra | Diseñado para flujos tradicionales rígidos; carece de la flexibilidad para que unidades técnicas o clínicas configuren plantillas rápidas y controlen plazos de forma automatizada [E-04] | Contacto comercial y servicios B2B | [Artikos](https://artikos.cl/compras/) | Dani |
| **SAP Ariba** | Indirecto | Grandes empresas con procesos de abastecimiento y proveedores complejos | Cotizar | Sourcing, gestión de proveedores, información de riesgo e integración empresarial | Complejidad de adopción extrema y altos costos de implementación, totalmente fuera del alcance de empresas medianas o del sector público descentralizado [E-03, E-04] | Venta corporativa e implementadores SAP | [SAP Ariba](https://www.sap.com/latinamerica/products/spend-management.html) | Benjamin |
| **Plataformas de búsqueda para oferentes:** LicitaLAB / Smartoffer / Licitabien / TicLibre | Indirecto (Lado Proveedor) | Empresas proveedoras que buscan licitaciones | Entre 0,5 UF y 5 UF/mes | Alertas tempranas de licitaciones publicadas y lectura de bases | Ayudan a quien *vende* a enterarse de negocios, pero no le sirven al *mandante* ni al *analista* para centralizar expedientes, vigilar poderes notariales vigentes ni asegurar la inmutabilidad de la oferta [E-02, E-03] | Suscripción web y marketing digital | [LicitaLAB](https://www.licitalab.cl/) / [Smartoffer](https://smartoffer.cl/) / [TicLibre](https://ticlibre.com/) | José / Fernando |
| **Consultoras externas de auditoría y compliance** | Indirecto | Empresas que requieren revisar expedientes o cumplimiento de terceros | Cotizar por proyecto | Revisión de expedientes, detección de observaciones e informes de auditoría | Entregas estáticas y puntuales; no proveen un sistema operativo activo con alertas automáticas de vencimiento ni evitan la pérdida de trazabilidad ante la rotación de personal [E-02, E-03] | Venta consultiva y contratos de servicios | [Colegio de Contadores de Chile](https://www.contach.cl/) | Dani |

> Tipo: **Directo** (otro producto, mismo cliente), **Indirecto** (otra forma de resolverlo:
> un servicio, una consultora, software para otro tamaño de empresa) o **Lo que hacen hoy**.
> Mínimo cinco filas, y una tiene que ser "lo que hacen hoy".
> SqlParameter: cotizar cuando el precio no es público.

## Lo que interesa al cliente

Los criterios con qué el cliente compara (precio, tiempo para empezar, si cubre la ley chilena, trabajo que le ahorra…). Basado en las entrevistas a encargados de proveedores, bases técnicas y analistas de ofertas (E-02, E-03, E-04):

* **Centralización y evitar la pérdida de conocimiento por rotación** (contar con un sitio seguro donde no se pierda el historial ni los documentos cuando un analista o encargado de licitaciones renuncia o deja la empresa) — *entrevista E-02*

* **Exigencia y verificación de antecedentes desde el "día cero"** (bloquear o descartar de inmediato al proveedor que no entregue la totalidad de los documentos obligatorios antes de adjudicar o contratar) — *entrevista E-03 y entrevista E-04*

* **Control de vigencia y alertas automáticas configurables** (establecer ciclos de actualización —por ejemplo, cada 365 días como indicó E-03— y recordatorios para renovar certificados de representación legal, balances y F-29) — *entrevista E-02, E-03 y E-04*

* **Seguridad jurídica y evidencia verificable ante directorios** (garantizar que la información no sea vulnerable a alteraciones, contando con bitácoras inmutables con hash encadenado y registro de firmas o trazabilidad de IP) — *entrevista E-01 y E-02*

* **Soporte para la revisión humana experta (Doble Check)** (permitir que el sistema organice los expedientes, reconociendo que la validación técnica final requiere la revisión manual de un experto debido al riesgo de falsificación documental) — *entrevista E-04*

* **Reducción de la fricción en la recolección de certificados dispersos** (disminuir el tiempo y esfuerzo que toma navegar por múltiples portales independientes como SII, PreviRed, Inspección del Trabajo y Dicom) — *entrevista E-02*

## El hueco

Para los analistas que arman ofertas y los responsables de solicitar y validar antecedentes de proveedores (tanto en el lado oferente como mandante), **ninguna alternativa actual centraliza la trazabilidad documental con versiones inmutables y control de vencimientos**, obligando a los equipos a gestionar expedientes en carpetas de Google Drive, cajones físicos y planillas desconectadas, lo que destruye el historial corporativo ante cada rotación de personal [E-02, E-03, E-04].

## Por qué el cliente todavía usa lo que usa

1. **Porque el uso de carpetas de Drive y planillas Excel es de adopción inmediata y no requiere integraciones complejas:** Ante la ausencia de un estándar tecnológico enfocado en la trazabilidad documental de licitaciones, las empresas aceptan asumir la ineficiencia operativa y la pérdida de documentos como un costo inevitable de su operación [E-02, E-04].

2. **Porque la verificación final de requisitos críticos exige juicio humano y no puede delegarse ciegamente:** Debido a la complejidad de las bases corporativas (como las de Agrosuper o Walmart) y al riesgo de documentos falsificados, las organizaciones asumen que la revisión de balances, personerías y certificados debe pasar obligatoriamente por el filtro manual de un analista o experto [E-02, E-04].

## Preguntas para las próximas entrevistas

1. ¿Qué herramientas utilizan actualmente y qué parte del proceso todavía deben hacer manualmente?
2. ¿Qué tendría que resolver una nueva solución para que estuvieran dispuestos a pagar por ella?
3. ¿Qué problemas han tenido con las herramientas actuales?
