# Plataforma de Licitaciones · Funcionalidades (v10) y prompt de construcción

Rol de la organización usuaria: **mandante**. La empresa (Aseguradora del Pacífico S.A., datos de ejemplo) convoca licitaciones; los proveedores postulan entregando documentos, que la empresa revisa y aprueba antes de marcarlos como proveedores válidos.

---

## Parte 1 · Funcionalidades de la versión actual

### 1. Acceso y cuenta

**Inicio de sesión**
- Correo y contraseña, con validación de correo vacío o con formato inválido, y de contraseña vacía.
- Botón para mostrar u ocultar la contraseña.
- Estado de carga ("Ingresando…") y mensaje de credenciales inválidas.

**Recuperar contraseña**, en 4 pasos:
1. Ingresar el correo.
2. Aviso de correo enviado.
3. Nueva contraseña, con reglas visibles: al menos 10 caracteres, una mayúscula, un número, y que ambas contraseñas coincidan.
4. Confirmación.

**Aceptar invitación**, en 2 pasos:

1. Nombre, contraseña y aceptación de términos.
2. Preferencias de aviso (documento de proveedor por vencer; proveedor sube documentos para revisar; resumen semanal).

Al terminar entra con rol de solo lectura.

**Roles**

- **Administradora** (Claudia Fuentes): puede aprobar, rechazar, validar, configurar y editar.
- **Solo lectura** (Tomás Ibarra, auditor): consulta y exporta. Un aviso permanente indica que no puede aprobar documentos ni validar proveedores.

### 2. Estructura general (shell)

- **Menú lateral colapsable**: Licitaciones, Solicitudes, Biblioteca documental y Auditoría. Muestra contadores: solicitudes por atender (rojo) y documentos por vencer (ámbar).
- **Selector de organización**: Aseguradora del Pacífico S.A. y Corredora Andes SpA.
- **Notificaciones** con marcar como leídas. Incluyen documentos subidos para revisar, proveedores listos para validar y documentos vencidos o por vencer (generados según los datos).
- **Ayuda contextual** según la sección.
- **Menú de usuario**: perfil, preferencias, seguridad y cerrar sesión.
- **Encabezado de página** con migas de pan, título, descripción, "actualizado", etiquetas de estado y acciones.
- **Diseño adaptable**: el menú se colapsa en pantallas angostas y las tablas tienen scroll horizontal.
- **Avisos breves** (toast) tras cada acción.

### 3. Licitaciones (listado)

- **Tabla** con: nombre y código, tipo, etapa, cierre de recepción, responsable, avance de proveedores ("x de n válidos", con barra) y alertas.
- **Etapas**: Recepción de solicitudes, Consultas, En evaluación, Adjudicada y Desierta.
- **Filtros**:
  
  - por etapa: Todas, Recepción, Consultas, En evaluación y Cerradas;
  - búsqueda por nombre, código o tipo;
  - responsable.
  
  Cuando nada coincide, se muestra un estado vacío con "Limpiar filtros".
- **Alertas automáticas**:
  
  - proveedor válido con un documento vencido (crítica);
  - solicitudes por atender;
  - licitación sin solicitudes aún.
- **Acciones**: Importar desde Excel (RF-11) y Nueva licitación (RF-12).

### 4. Expediente de licitación

- **Indicadores**:
  - cierre de recepción (días restantes);
  - proveedores válidos (x de n, con barra);
  - documentos por revisar;
  - responsable.
- **Acciones**: Exportar expediente (simulado) e Invitar proveedores (simulado; solo en etapas activas).
- **Pestaña Proveedores (RF-13):**
  - tabla de solicitudes: proveedor y RUT, fecha, avance de documentos, estado y alerta de vencimiento;
  - estados de solicitud: Proveedor válido, Lista para validar, Por revisar, Documentos incompletos y Observada.
- **Pestaña Documentos exigidos:**
  - cada documento exigido muestra su plantilla (formato modelo o emisor), sus criterios, su vigencia, cuántos proveedores lo tienen aprobado y si su documento tipo ya fue generado (por ejemplo, `Acuerdo_de_confidencialidad_LIC-2026-041.pdf`);
  - botón **Generar documentos tipo** (RF-14).
- **Pestaña Hitos**: línea de tiempo con estados hecho, en curso y próximo.
- **Pestaña Actividad**: quién hizo qué, cuándo y desde qué IP.

### 5. Solicitud de proveedor (panel lateral) · RF-13

- **Datos del proveedor**: RUT, contacto, correo, licitación, fecha de recepción y estado.
- **Banner de estado**: bloqueada (lista los documentos faltantes), lista para validar, válida, o válida con documentos vencidos.
- **Barra de avance** de documentos aprobados.
- **Lista de documentos exigidos**, cada uno con:
  - versión, fecha de entrega y vigencia;
  - estado: Aprobado, Por revisar, Sin entregar, Vencido, Rechazado o Por firmar;
  - motivo del rechazo, si lo hay;
  - botones:
    - **Plantilla y criterios**, que abre la plantilla del documento (RF-15) con opción de volver a la solicitud;
    - **Aprobar**: muestra los criterios de revisión de la plantilla para confirmarlos;
    - **Rechazar**: exige un motivo y avisa al proveedor;
    - **Pedir al proveedor**: correo con mensaje editable;
    - **Simular carga del proveedor**: crea una nueva versión que queda por revisar.
- **Marcar como proveedor válido**: bloqueado mientras falte algún documento aprobado y vigente. Si está bloqueado, un modal lista lo que falta; si está listo, pide confirmación.
- **Pedir documentos faltantes** (todos en un solo correo) y **Quitar validación**.
- **Documentos reutilizables**: un documento aprobado de un proveedor sirve para todas sus solicitudes.

### 6. Solicitudes (cola de trabajo)

- Todas las solicitudes de todas las licitaciones.
- Filtros: Por atender, Incompletas u observadas, Proveedores válidos y Todas.
- Orden por prioridad: listas para validar primero.

### 7. Biblioteca documental

**Pestaña Tipos de documento (RF-14, RF-16, RF-17)**
- **18 tipos de documento** agrupados en Financiero, Laboral, Legal, Comercial y Certificación. Algunos son: balance estandarizado, F-29, informe comercial, boleta de garantía, cotizaciones previsionales, F30, accidentes laborales, multas laborales, reglamento interno, causas laborales y civiles, vigencia de poderes, declaración jurada, acuerdo de confidencialidad, oferta económica, ISO 27001, Tier III, licencia de agente de aduanas y OEA.
- **Plazos editables por tipo**: vigencia en días (vacío = no vence) y días de aviso antes del vencimiento.
- **Validación de plazos contra reglas (RF-17)**, de dos tipos:
  
  - **Ley**, por ejemplo: DL 3.500, Ley 20.123, Ley 16.744 y Código del Trabajo;
  - **Política de compras** de la empresa.
  
  Las reglas pueden ser de máximo o de mínimo de días. Se marca "Cumple la ley", "Cumple la política", "Sin regla" o "No cumple" con su motivo. El aviso debe ser menor que la vigencia, y "Validar y guardar" queda bloqueado mientras haya errores.
- **Columna Plantilla del documento**, con acceso a editar la plantilla (RF-15).
- **Agregar tipo de documento**: nombre, emisor, categoría, vigencia y aviso.

**Plantilla de cada tipo de documento (RF-15)**, en un panel:

- datos del tipo: categoría, emisor, plazos y regla;
- formato modelo descargable, que se puede reemplazar o agregar (simulado);
- formato aceptado y firma requerida;
- instrucciones para el proveedor;
- criterios de revisión (agregar y quitar);
- si existe un documento tipo asociado, indica que el formato se genera automáticamente desde él.

**Pestaña Documentos tipo (RF-14)**
- **Campos guardados del mandante**:
  - **Empresa**: razón social, RUT, giro y dirección;
  - **Representante legal**: nombre, RUT y cargo;
  - **Contacto**: correo de licitaciones y teléfono;
  - **Condiciones comerciales**: monto de la boleta de seriedad, vigencia mínima de la boleta, ciudad de firma y tribunales competentes.

  Además:
  - se pueden agregar campos propios;
  - cada campo indica en cuántos documentos tipo se usa y avisa si está vacío pero en uso;
  - "Guardar campos" y "Descartar".
- **Documentos tipo**: textos base con campos entre « ». Los de ejemplo son: acuerdo de confidencialidad, declaración jurada, texto tipo de boleta de garantía, carta de invitación y formulario de oferta económica.
  - **Editor**: nombre, asociación a un tipo de documento exigido, texto base y botones para insertar campos (del mandante, de la licitación y del proveedor).
  - **Vista previa** con los datos de la licitación elegida, coloreada según el origen del dato. Los campos vacíos y los desconocidos se destacan, y un campo desconocido impide guardar.
  - **Campos automáticos**: código, nombre, tipo, cierre y responsable de la licitación, fecha de hoy, y proveedor, RUT y representante del proveedor (estos últimos los completa cada proveedor).
- **Generar documentos tipo por licitación**: desde el expediente, o al crear la licitación con la opción marcada por defecto. Cada uno tiene vista previa, y no se puede generar si le faltan campos.

**Protección de datos sensibles**
- Los campos guardados y el contenido de los documentos tipo se muestran enmascarados (por ejemplo, "96••••••") y no se pueden editar sin confirmar la contraseña de la sesión.
- Abrir o crear un documento tipo, y ver las vistas previas, pide la contraseña.
- Una vez desbloqueados, quedan visibles X minutos (1, 5, 10, 15 o 30; por defecto 5), con cuenta regresiva, "Bloquear ahora" y bloqueo automático, que también cierra el documento abierto. Cerrar sesión también los bloquea.
- Los desbloqueos, los intentos fallidos y los cambios de tiempo quedan en Auditoría.
- **Estado actual del prototipo:** cualquier contraseña no vacía desbloquea, y el bloqueo tras 3 intentos fallidos está desactivado.

**Pestaña Vencimientos (RF-18)**
- Documentos aprobados de proveedores con vencimiento: documento, proveedor y contacto, fecha, estado ("Venció hace X días", "Vence en X días" o "Vigente") y fecha del aviso automático.
- Filtros: Requieren acción y Todos con vencimiento.
- Botón **Pedir actualización**: correo editable al contacto del proveedor.
- El aviso automático sale según los días de aviso de cada tipo. Si cambias el plazo, la lista se recalcula.

### 8. Nueva licitación (RF-12)

- **Datos**: código automático, tipo de licitación, nombre, cierre de recepción (no puede ser anterior a hoy) y responsable.
- **Documentos exigidos al proveedor**:
  - parten de una selección sugerida por tipo, o se eligen a mano;
  - se presentan como checklist por categoría;
  - se marcan los que son propios del rubro;
  - se valida que haya al menos uno.
- **Opción de generar los documentos tipo al crear**.

### 9. Importar desde Excel (RF-11)

- **Plantilla descargable** .xlsx, con una hoja de ejemplo y otra de instrucciones. Si la librería no carga, se descarga como .csv.
- **Columnas**: Código, Nombre, Tipo de licitación, Responsable, Cierre de recepción, Etapa, Fecha de etapa y Estado de etapa. Va una fila por etapa.
- **Archivos aceptados**: .xlsx, .xls y .csv, de hasta 5 MB. El .csv puede venir separado por punto y coma o por coma.
- **Vista previa validada** por licitación:
  - KPIs: licitaciones listas, etapas y licitaciones con errores;
  - errores por fila: código ya existente, fecha inválida, tipo inexistente, responsable desconocido, faltan columnas o datos.

  Solo se importan las licitaciones válidas, con la plantilla de su tipo.
- **Archivo de ejemplo** que incluye errores.

### 10. Auditoría

- **Registro de eventos**: fecha y hora, usuario, tipo, acción, objeto, licitación, IP y huella.
- **Tipos de evento**: Documentos, Licitaciones, Plantillas, Configuración, Firmas, Sesiones y Permisos.
- **Búsqueda y filtros** por usuario y por tipo; paginación; Exportar CSV (simulado).
- **Detalle de cada evento** en un panel (con ID de evento y "Copiar enlace").
- **Todas las acciones del sistema quedan registradas**, incluidas las de los proveedores y las del sistema.

### 11. Datos de ejemplo incluidos

- **7 licitaciones** (041 a 028), en distintas etapas.
- **9 proveedores** y **11 solicitudes**, con casos variados:
  - válido;
  - válido con un documento por vencer;
  - por revisar;
  - incompleto, con un documento vencido;
  - observado, con un documento rechazado;
  - listo para validar.
- La fecha "de hoy" del prototipo es el 02 nov 2026. Los datos no se guardan al recargar la página.

---

## Parte 2 · Prompt para construir la plataforma desde cero

> Copia desde aquí.

```
Construye una aplicación web llamada "Plataforma de Licitaciones" en español de Chile, para una empresa MANDANTE que convoca licitaciones privadas y gestiona la documentación de los proveedores que postulan. Prioriza claridad, trazabilidad y control documental.

## Contexto y roles
- Organización usuaria: la empresa mandante (multi-organización: un usuario puede pertenecer a varias y cambiar entre ellas).
- Roles internos: Administrador (aprueba, rechaza, valida proveedores, configura) y Solo lectura (consulta y exporta; nunca modifica). Mostrar un aviso permanente al rol de solo lectura.
- Actor externo: Proveedor, que postula a licitaciones y sube documentos (en esta versión su carga puede simularse desde la vista del mandante con "Simular carga del proveedor").

## Navegación
Menú lateral colapsable: Licitaciones · Solicitudes · Biblioteca documental · Auditoría, con contadores (solicitudes por atender, documentos por vencer). Encabezado con selector de organización, notificaciones, ayuda contextual por sección y menú de usuario (perfil, preferencias, seguridad, cerrar sesión). Cada página: migas de pan, título, descripción, "actualizado hace…", etiquetas de estado y acciones. Diseño adaptable (menú colapsado bajo 1080 px, tablas con scroll horizontal). Toast tras cada acción.

## Acceso
1. Login con validaciones (correo vacío/formato, contraseña vacía), mostrar/ocultar contraseña, estado de carga y error de credenciales.
2. Recuperar contraseña en 4 pasos (correo → aviso de correo enviado → nueva contraseña con reglas visibles: ≥10 caracteres, una mayúscula, un número, coinciden → confirmación).
3. Aceptar invitación: nombre, contraseña, términos; luego preferencias de notificación.

## Modelo de datos (mínimo)
- Licitacion: id, codigo (LIC-AAAA-NNN), nombre, tipo, etapa (recepcion | consultas | evaluacion | adjudicada | desierta), cierreRecepcion, responsable, documentosExigidos[tipoDocumentoId], etapas[{nombre, fecha, estado: hecha|en_curso|proxima}], seleccionBase?.
- Proveedor: id, razonSocial, rut, contacto, correo.
- Solicitud: id, licitacionId, proveedorId, fechaRecepcion, validadoEn?, validadoPor?.
- DocumentoProveedor (uno por proveedor × tipo, reutilizable entre solicitudes): estado (sin_entregar | por_revisar | aprobado | por_firmar | rechazado), version, fechaEmision, motivoRechazo, historial.
- TipoDocumento: id, nombre, emisor, categoria (Financiero | Laboral | Legal | Comercial | Certificación), vigenciaDias (null = no vence), avisoDias, regla {tipo: ley|politica, max?|min?, referencia}.
- PlantillaDocumento (una por TipoDocumento): formatoModelo (archivo y versión), formatoAceptado, firmaRequerida, instrucciones, criteriosRevision[].
- CampoMandante: nombre, grupo (Empresa | Representante legal | Contacto | Condiciones comerciales | Otros), valor.
- DocumentoTipo: id, nombre, tipoDocumentoId? (formato modelo de un documento exigido), textoBase con campos «Nombre de campo».
- DocumentoGenerado: licitacionId, documentoTipoId, version, fecha, archivo.
- EventoAuditoria: fechaHora, usuario, tipo (Documentos | Licitaciones | Plantillas | Configuración | Firmas | Sesiones | Permisos), accion, objeto, licitacion, ip, huella. Solo inserción, inalterable.

## Reglas de negocio
- Estado derivado de un documento aprobado: si fechaEmision + vigenciaDias < hoy → "vencido". Está "por vencer" si faltan ≤ avisoDias.
- Estado de una solicitud: válida (si fue validada) | lista para validar (todos los exigidos aprobados y vigentes) | observada (algún rechazado) | incompleta (alguno sin entregar o vencido) | por revisar.
- RF-13: solo se puede marcar a un proveedor como válido si TODOS los documentos exigidos están aprobados y vigentes. Si no, bloquear y listar los faltantes. Permitir quitar la validación. Un proveedor válido con un documento vencido genera una alerta crítica.
- Aprobar un documento exige mostrar y confirmar los criterios de revisión de su plantilla. Rechazar exige un motivo y notifica al proveedor.
- RF-16/RF-17: vigencia y aviso editables por tipo. Validar contra la regla (ley o política, máximo o mínimo); el aviso debe ser menor que la vigencia. No guardar con errores. Mostrar "Cumple la ley" / "Cumple la política" / "Sin regla" / "No cumple" con su motivo.
- RF-18: aviso automático al proveedor cuando faltan avisoDias. Vista de vencimientos con "Pedir actualización" (correo editable). Registrar todo.
- Toda acción (cargas de proveedores, aprobaciones, rechazos, validaciones, cambios de configuración, generación de documentos, desbloqueos, sesiones, permisos) crea un EventoAuditoria.

## Pantallas y funcionalidades
1. Licitaciones: tabla (nombre/código, tipo, etapa, cierre, responsable con avatar, "x de n válidos" con barra, alertas), filtros por etapa, búsqueda, filtro por responsable y estado vacío. Acciones: "Importar desde Excel" y "Nueva licitación".
2. Expediente: indicadores (cierre con días restantes, proveedores válidos, documentos por revisar, responsable) y pestañas:
   - Proveedores: solicitudes con avance y estado. Al abrir una, panel lateral con datos del proveedor, banner de estado, avance y lista de documentos con acciones (Plantilla y criterios, Aprobar, Rechazar, Pedir al proveedor, Simular carga), además de "Pedir documentos faltantes", "Marcar como proveedor válido" y "Quitar validación".
   - Documentos exigidos: plantilla, criterios, vigencia, cuántos proveedores lo tienen aprobado, archivo generado. Botón "Generar documentos tipo".
   - Hitos: línea de tiempo.
   - Actividad: quién, qué, cuándo, IP.
3. Solicitudes: cola de trabajo global, con filtros Por atender / Incompletas u observadas / Válidos / Todas, ordenada por prioridad.
4. Biblioteca documental, en 3 pestañas:
   a) Tipos de documento: tabla editable de plazos con validación normativa, columna de plantilla y formulario "Agregar tipo".
   b) Documentos tipo: "Campos guardados del mandante" (agrupados, con alerta de vacíos en uso, agregar campo propio, guardar/descartar) y tarjetas de documentos tipo. Editor con texto base usando «campo», chips para insertar campos (mandante / licitación / proveedor, con colores distintos), vista previa con los datos de una licitación elegida (destacar vacíos y desconocidos; un campo desconocido impide guardar) y asociación opcional a un tipo de documento exigido.
   c) Vencimientos: documentos de proveedores vencidos o por vencer, fecha de aviso automático y "Pedir actualización".
   Además, un panel "Plantilla del documento" por tipo (RF-15): formato modelo descargable y reemplazable, formato aceptado, firma requerida, instrucciones y criterios de revisión editables. Si hay un documento tipo asociado, indicarlo y enlazarlo.
5. Nueva licitación (RF-12): código automático, tipo, nombre, cierre (≥ hoy), responsable. Checklist de documentos exigidos por categoría, a partir de una selección sugerida por tipo o a mano, marcando los propios del rubro. Opción "Generar documentos tipo al crear" activada por defecto.
6. Importar desde Excel (RF-11): plantilla .xlsx descargable (hoja de ejemplos + hoja de instrucciones). Columnas: Código, Nombre, Tipo de licitación, Responsable, Cierre de recepción, Etapa, Fecha de etapa, Estado de etapa (una fila por etapa). Acepta .xlsx/.xls/.csv de hasta 5 MB. Vista previa con KPIs y errores por fila (columnas faltantes, código duplicado, fecha inválida dd-mm-aaaa, tipo inexistente, responsable desconocido, sin etapas). Importar solo las licitaciones válidas.
7. Generar documentos tipo (RF-14): reemplazar «campos» con los campos del mandante y los datos de la licitación. Los datos del proveedor quedan como espacios a completar por cada proveedor. No generar si faltan campos. Nombrar el archivo como <DocumentoTipo>_<Código>.pdf y versionarlo.
8. Auditoría: tabla con búsqueda, filtros por usuario y tipo, paginación, exportar CSV y panel de detalle (ID de evento, IP, huella, copiar enlace).

## Seguridad y datos sensibles
- Los campos guardados del mandante y el contenido de los documentos tipo son sensibles. Mostrarlos enmascarados y no editables hasta que el usuario reconfirme su contraseña de sesión. Quedan desbloqueados por N minutos (configurable por el administrador: 1/5/10/15/30; por defecto 5), con cuenta regresiva, "Bloquear ahora" y bloqueo automático al vencer el tiempo o al cerrar sesión.
- Tras 3 intentos fallidos, bloquear 60 s. Registrar desbloqueos, fallos y cambios de tiempo en Auditoría.
- La reautenticación y el enmascaramiento deben aplicarse en el SERVIDOR: la API no entrega valores sensibles sin un token de reautenticación vigente.
- Considerar la Ley 21.719 de protección de datos (Chile), control de acceso por rol y organización, y auditoría inalterable.

## Diseño
Interfaz sobria y profesional: tipografía Inter, fondo claro, tarjetas con borde #E1E5EC y radio de 12 px, azul primario #2459D8, verde de éxito #17734A, ámbar de advertencia #8A5300, rojo de error #B42724. Íconos Phosphor. Chips de estado con ícono y color. Paneles laterales de 520–640 px para detalle y edición, y modales de confirmación para acciones críticas. Accesible: foco visible, roles ARIA en diálogos y alertas, y estados vacíos con una acción para salir de ellos.

## Datos de ejemplo
Incluir 7 licitaciones en distintas etapas, 9 proveedores y 11 solicitudes que cubran todos los estados (válido, válido con documento por vencer, por revisar, incompleto con vencido, observado con rechazado, listo para validar), 18 tipos de documento, 5 documentos tipo y un campo del mandante vacío, para mostrar las alertas.

## Entregables esperados
Aplicación funcional con navegación completa y todas las reglas anteriores, más un modelo de datos y una API (o un mock) separables del frontend, para luego conectarlos a un backend real con autenticación, almacenamiento de archivos y envío de correos.
```

> Notas:
> - Los valores de las reglas legales (por ejemplo, máximo 30 días para el F30) son ejemplos; deben validarse con el equipo legal.
> - Las piezas que aún no existen en el prototipo, como el portal del proveedor, la gestión de consultas (Q&A) y la corrección del orden de etapas Consultas → Recepción, no se incluyeron en el prompt. Puedes agregarlas como requisitos adicionales.
