# Por qué ahora — PrismaLance — Sistema de trazabilidad de licitaciones

**Estado:** Hipótesis de negocio en validación.  
**Nombre del producto:** Por definir.  
**Dominio:** Gestión documental y trazabilidad de licitaciones privadas.

## Qué cambió

El desafío consiste en determinar por qué una solución especializada en la gestión documental y la trazabilidad de licitaciones puede convertirse en una oportunidad de negocio hoy, y no hace cinco años.

- **Mayor necesidad de trazabilidad y control documental.** Las empresas que participan en licitaciones deben recopilar antecedentes financieros, tributarios, laborales, legales y técnicos. Según las entrevistas realizadas, estos documentos pueden encontrarse dispersos entre distintas fuentes, áreas y responsables. La salida de un trabajador puede provocar la pérdida del historial de ofertas, seguimientos y resultados anteriores. Esta evidencia apunta a un problema operativo, aunque todavía es necesario medir su frecuencia y costo en distintos clientes potenciales.

- **Regulación y digitalización de los procesos de contratación.** La Ley N.º 21.634, que moderniza la Ley N.º 19.886 sobre contratos administrativos de suministro y prestación de servicios, fue publicada el 11 de diciembre de 2023. Su reglamento se encuentra asociado al Decreto Supremo N.º 661 de 2024. Estos cambios forman parte de la evolución del sistema chileno de compras públicas, pero no deben interpretarse como una obligación general de contratar una plataforma privada de trazabilidad. El foco comercial inicial de PrismaLance es la gestión de licitaciones privadas, por lo que el efecto concreto de esta regulación sobre sus clientes potenciales debe validarse.

  Fuente: Biblioteca del Congreso Nacional de Chile, Ley N.º 21.634 y normativa relacionada.

- **Disponibilidad de datos públicos de contratación.** ChileCompra mantiene conjuntos de datos abiertos sobre licitaciones y órdenes de compra del sistema público. Estos recursos pueden ser útiles para estudiar el mercado y explorar integraciones futuras, pero no equivalen a disponer automáticamente de la documentación interna de una licitación privada.

  Fuente: Portal de datos abiertos de ChileCompra.

- **Madurez y accesibilidad de las tecnologías web.** Actualmente es posible construir aplicaciones web empresariales con gestión de usuarios, bases de datos relacionales, almacenamiento documental, control de acceso y registros de auditoría utilizando tecnologías maduras. Esto permite desarrollar una primera versión especializada sin tener que construir toda la infraestructura tecnológica desde cero.

### ¿Por qué ahora y no hace cinco años?

La oportunidad no depende de una tecnología recién inventada. Se apoya en la combinación de un problema operativo identificado en entrevistas, tecnologías web accesibles y la posibilidad de desarrollar una herramienta enfocada en un proceso empresarial específico.

Sin embargo, esta combinación solo justifica explorar el negocio. Para demostrar que existe una oportunidad comercial, PrismaLance debe verificar que el problema se repite entre varias empresas, tiene consecuencias relevantes y justifica pagar por una solución especializada.

## Disruptiva o incremental

- **A quién le venden primero:**

  Empresas proveedoras que participan recurrentemente en licitaciones privadas y que necesitan preparar, organizar y dar seguimiento a ofertas comerciales. El segmento inicial podría incluir empresas de servicios tecnológicos, proveedores industriales y otras organizaciones que deben entregar documentación financiera, legal, laboral y técnica para competir por contratos.

  La prioridad debe ser identificar empresas con procesos recurrentes y problemas verificables, no asumir que todas las compañías proveedoras experimentan las mismas dificultades.

- **Qué deja sin atender la solución establecida:**

  Las herramientas generales de almacenamiento, correo electrónico y hojas de cálculo permiten guardar documentos y administrar tareas. Sin embargo, una empresa puede seguir necesitando relacionar cada documento con una licitación concreta, identificar quién lo cargó o aprobó, conservar el historial de versiones, controlar plazos y reconstruir qué ocurrió con una oferta enviada.

  La hipótesis de PrismaLance es que existe una oportunidad para integrar estas actividades en un flujo especializado, en vez de obligar al equipo comercial o legal a reconstruir manualmente el historial desde distintas herramientas.

  Esta brecha debe contrastarse con las soluciones que los clientes ya utilizan y con su disposición a cambiar de proceso.

- **Entra por:** ninguna de las dos categorías de disrupción está demostrada todavía.

- **Entonces es:** **incremental, como hipótesis inicial**, porque propone mejorar un proceso existente mediante centralización, control y trazabilidad. No crea una categoría de mercado completamente nueva ni se ha demostrado que desplace a los proveedores establecidos mediante una estrategia disruptiva.

  La clasificación podría revisarse si las entrevistas demuestran que la solución permite atender a empresas que actualmente no pueden gestionar licitaciones por su costo o complejidad. Por ahora, no hay evidencia suficiente para afirmarlo.

## La tecnología que lo hace posible

- **Qué tecnología:**

  El diseño técnico inicial considera una aplicación web con arquitectura monolítica por capas:
  - **Frontend:** Vue.
  - **Backend:** Go.
  - **Base de datos:** PostgreSQL.
  - **Comunicación:** API HTTP, previsiblemente REST.
  - **Despliegue:** Docker como alternativa inicial para estandarizar los ambientes.
  - **Seguridad:** autenticación, autorización por roles y registro de acciones relevantes.
  - **Gestión documental:** almacenamiento de archivos y persistencia de sus metadatos, versiones y relaciones con las licitaciones.
  - **Tareas programadas:** mecanismo para ejecutar recordatorios y otras operaciones diferidas cuando se incorporen al alcance.

  Estas decisiones corresponden a la arquitectura propuesta y deberán confirmarse durante la implementación. El framework HTTP de Go, la estrategia concreta de autenticación, el almacenamiento de archivos y la tecnología de tareas programadas todavía deben definirse.

- **Qué se volvió posible o barato con ella:**

  Una arquitectura web permite desarrollar una primera versión que centralice las licitaciones, organice los antecedentes asociados y registre los cambios realizados por los usuarios.

  Una base de datos relacional como PostgreSQL permite relacionar empresas, licitaciones, usuarios, documentos y eventos. El backend en Go permite implementar las reglas de negocio y los controles de acceso, mientras que Vue permite construir una interfaz para operar el sistema desde un computador de oficina.

  El objetivo inicial es desarrollar un producto mantenible y verificable sin recurrir prematuramente a una arquitectura de microservicios.

- **Nivel de madurez:**

  Las tecnologías seleccionadas son maduras y se utilizan en aplicaciones empresariales. Esto reduce la incertidumbre técnica de construir una aplicación web convencional.

  No obstante, la madurez del stack no demuestra que la solución completa esté validada ni que existan clientes dispuestos a pagar por ella. La principal incertidumbre se encuentra en la necesidad comercial, el alcance adecuado del producto y su diferenciación frente a las herramientas existentes.

- **¿La tiene cualquiera?**

  Sí. Vue, Go, PostgreSQL y Docker son tecnologías disponibles para cualquier equipo de desarrollo con las competencias necesarias.

  La diferenciación no estará en utilizar estas tecnologías, sino en construir un flujo especializado para la gestión de licitaciones: relaciones entre documentos y procesos, control de versiones, historial de acciones, seguimiento de plazos y conservación de los resultados de ofertas anteriores.

  Si el producto evoluciona, podrían explorarse integraciones autorizadas con correo electrónico, servicios de firma electrónica y fuentes de información externas. Estas capacidades no deben presentarse como funcionalidades disponibles hasta que se definan, implementen y validen.

## El supuesto que puede fallar

El supuesto central es que **existe un segmento de empresas que participa recurrentemente en licitaciones privadas, sufre problemas suficientemente costosos de gestión documental y seguimiento, y está dispuesto a pagar por una plataforma especializada**.

Las entrevistas iniciales identificaron dificultades como la dispersión de documentos, los plazos de recopilación de antecedentes de dos a tres semanas en determinados procesos, la pérdida de continuidad cuando cambia el personal y la falta de seguimiento después de enviar una oferta.

Estos antecedentes justifican continuar investigando, pero no demuestran por sí solos que el problema sea generalizado, que todas las demoras puedan atribuirse a la falta de una plataforma o que los entrevistados tengan intención de comprarla.

- **Supuesto:**

  Las empresas objetivo experimentan estos problemas con suficiente frecuencia y costo como para justificar el uso y pago de una solución centralizada. Además, el producto debe aportar suficiente valor respecto de sus herramientas actuales para que el cambio de proceso resulte conveniente.

- **Pregunta de entrevista que lo verifica:**

  «Piensa en la última licitación privada en la que participó tu empresa. ¿Cómo recopilaron, revisaron, aprobaron y enviaron los documentos? ¿Dónde registraron los plazos y el seguimiento posterior? ¿Qué problemas concretos ocurrieron, cuánto tiempo o dinero les costaron y cómo los resolvieron? Si pudieras mejorar una parte de ese proceso, ¿cuál sería y por qué?»

  Después de comprender el proceso actual, se puede contrastar la propuesta:

  «Si existiera una plataforma que centralizara los documentos por licitación, conservara el historial de versiones y responsables, y facilitara el seguimiento de plazos y resultados, ¿qué tendría que resolver para que tu empresa considerara pagar por ella? ¿Quién decidiría la compra y con qué presupuesto?»

  Es importante preguntar primero por experiencias reales y después por la solución propuesta. Así se evita interpretar una opinión favorable sobre la idea como evidencia suficiente de intención de compra.

- **A quién se la van a hacer, y cuándo:**

  A responsables comerciales, encargados de propuestas, personal jurídico y trabajadores que preparen o revisen antecedentes para licitaciones. Se debe priorizar a personas de empresas que participen recurrentemente en licitaciones privadas y que puedan describir un proceso reciente.

  Las entrevistas deben realizarse antes de comprometer el alcance completo del MVP. Cuando sea posible, conviene solicitar ejemplos anonimizados de planillas, listas de requisitos o flujos documentales para contrastar los relatos con el trabajo real.

  El siguiente paso es verificar si el problema se repite entre empresas independientes, identificar quién sería el comprador y determinar si existe disposición a realizar un piloto o pagar por la solución.

## Conclusión

PrismaLance está explorando una oportunidad en la gestión y trazabilidad de licitaciones privadas. Las entrevistas iniciales sugieren que la dispersión documental, la pérdida del historial comercial y el seguimiento manual pueden dificultar la preparación y administración de ofertas.

La disponibilidad de tecnologías web maduras permite desarrollar una solución especializada con una arquitectura inicial relativamente sencilla. Sin embargo, la tecnología no constituye por sí sola una ventaja competitiva y la regulación de compras públicas no demuestra una obligación general de adoptar este tipo de plataforma.

Por tanto, la razón para avanzar hoy es la posibilidad de resolver un problema operativo concreto con tecnologías accesibles. La viabilidad del negocio dependerá de demostrar que ese problema es recurrente, relevante y suficientemente valioso para que un segmento definido de empresas esté dispuesto a pagar por resolverlo.
