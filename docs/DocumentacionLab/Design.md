# Design — UI, UX y sistema visual

> Plantilla reutilizable para definir dirección visual, experiencia de usuario, componentes y reglas frontend. Está pensada para trabajar con Atomic Design sin obligar a construir todo el catálogo antes del producto.

## 1. Identidad visual del producto

| Campo | Definición |
| --- | --- |
| Nombre del producto | TenderSecure |
| Personalidad visual | Formal, sobria y clara |
| Audiencia principal | Empresas mandantes que gestionan licitaciones privadas y sus proveedores |
| Sensación deseada | Confianza, orden y control |
| Referencias visuales | [Prototipo TenderSecure](../Prototipo/TenderSecure.html) |

## 2. Principios de diseño

- **Claridad primero:** la interfaz debe explicar el estado actual y la acción siguiente.
- **Accesibilidad por defecto:** contraste, foco visible, navegación por teclado y objetivos táctiles adecuados.
- **Componentes reutilizables:** preferir composición antes que crear variantes específicas por pantalla.
- **Estados explícitos:** cada vista debe cubrir carga, vacío, error, éxito y permisos insuficientes.
- **Consistencia sobre novedad:** no crear un patrón nuevo si ya existe uno equivalente en el sistema.

## 3. Design tokens

### Color

| Token | Uso | Valor |
| --- | --- | --- |
| `color.primary` | Acción principal, links destacados | `#2459D8` |
| `color.secondary` | Acciones secundarias | `#142033` |
| `color.success` | Confirmaciones | `#17734A` |
| `color.warning` | Alertas preventivas | `#8A5300` |
| `color.danger` | Errores o acciones destructivas | `#B42724` |
| `color.surface` | Fondos de tarjetas | `#FFFFFF` |
| `color.text` | Texto principal | `#142033` |
| `color.textMuted` | Texto secundario | `#556175` |

### Tipografía

| Token | Uso | Valor |
| --- | --- | --- |
| `font.family.base` | Texto general | `Inter, system-ui, sans-serif` |
| `font.size.xs` | Ayudas, captions | `12px` |
| `font.size.sm` | Texto compacto | `13px` |
| `font.size.md` | Texto base | `14px` |
| `font.size.lg` | Subtítulos | `18px` |
| `font.size.xl` | Títulos | `26px` |

### Espaciado, radios y sombras

| Token | Uso | Valor |
| --- | --- | --- |
| `space.1` | Separaciones mínimas | `4px` |
| `space.2` | Separaciones pequeñas | `8px` |
| `space.4` | Separación estándar | `16px` |
| `space.6` | Bloques medianos | `24px` |
| `radius.sm` | Inputs, badges | `8px` |
| `radius.md` | Cards, modales | `12px` |
| `shadow.card` | Tarjetas elevadas | `0 4px 14px rgba(15,30,58,.08)` |

## 4. Accesibilidad

- Cumplir WCAG 2.2 AA cuando aplique.
- Todo input debe tener `label` visible o accesible.
- Todo control interactivo debe tener estado `focus-visible`.
- No depender sólo del color para comunicar estado.
- Objetivos táctiles mínimos: `44px x 44px`.
- Modales y menús flotantes deben atrapar/liberar foco correctamente.
- Todo debe poder usarse con teclado: `Tab` para avanzar, `Enter` o `Espacio` para activar y `Esc` para cerrar modales y menús.
- Los enlaces y botones deben ser elementos reales (`<a href>`, `<button>`), no texto con un clic.

## 5. Arquitectura de componentes con Atomic Design

### Átomos

Componentes base indivisibles.

| Componente | Responsabilidad | Estados mínimos | Recomendación |
| --- | --- | --- | --- |
| `Button` | Ejecutar acciones | `default`, `hover`, `focus`, `disabled`, `loading` | Propio |
| `Input` | Capturar texto | `default`, `focus`, `error`, `disabled` | Propio |
| `Label` | Nombrar campos | `default`, `required`, `disabled` | Propio |
| `Icon` | Mostrar pictogramas | `size`, `color` | Librería SVG |
| `Badge` | Comunicar estado breve | `success`, `warning`, `danger`, `neutral` | Propio |
| `Spinner` | Carga breve | `sm`, `md`, `lg` | Propio |

### Moléculas

Combinaciones pequeñas de átomos.

| Componente | Responsabilidad | Composición sugerida |
| --- | --- | --- |
| `FormField` | Campo con label, ayuda y error | `Label + Input + HelpText + ErrorText` |
| `SearchBar` | Búsqueda textual | `Input + Icon + optional Button` |
| `Toast` | Notificación temporal | Librería de cola + estilo propio |
| `Tabs` | Navegación entre secciones | Headless accesible + estilo propio |
| `DropdownMenu` | Acciones contextuales | Headless accesible |

### Organismos

Bloques funcionales de alto nivel.

| Componente | Responsabilidad | Decisión |
| --- | --- | --- |
| `DataTable` | Listar, ordenar y paginar datos | Usar librería si requiere filtros/orden avanzado |
| `Modal` | Confirmaciones y formularios flotantes | Headless accesible |
| `Sidebar` | Navegación principal | Propio |
| `Header` | Contexto, usuario y acciones globales | Propio |
| `FilterPanel` | Agrupar filtros de búsqueda | Propio |
| `Card` | Contenedor composable | Propio con subcomponentes |

### Templates / layouts

| Layout | Uso | Reglas |
| --- | --- | --- |
| `BaseLayout` | Sitios públicos | Header + contenido + footer |
| `DashboardLayout` | Backoffice | Sidebar + topbar + área scrollable |
| `AuthLayout` | Login/registro | Formulario centrado o dos columnas |
| `CrudLayout` | Mantenedores | Título + acciones + filtros + tabla |
| `MasterDetailLayout` | Lista + detalle | Paneles con scroll independiente |
| `FullscreenLayout` | Flujos inmersivos | Sin navegación global |

## 6. Reglas de composición

- `CardProduct`, `CardUser`, `CardEvent`, etc. sólo se crean si tienen comportamiento propio; si no, usar `<Card>` composable.
- Evitar props booleanas acumulativas tipo `isBig`, `isRed`, `hasBorder`, `compact`, `adminMode`. Preferir `variant`, `size` y composición.
- Si un componente maneja foco, teclado, portales o colisiones de pantalla, preferir librería headless.
- Separar componentes UI puros de componentes conectados a datos.
- La interfaz es responsive: todas las pantallas deben funcionar completas en móvil y en escritorio.
- En pantallas angostas, el menú lateral se contrae, las columnas pasan a una sola y las tablas se desplazan en horizontal.

## 7. Patrones de pantalla

### Listado CRUD

Debe incluir:

- Título y descripción breve.
- Acción primaria visible.
- Filtros principales.
- Tabla/lista con estados de carga, vacío y error.
- Paginación o scroll controlado.
- Confirmación para acciones destructivas.

### Formulario

Debe incluir:

- Validación visible por campo.
- Mensaje general de error si falla el submit.
- Acción primaria y secundaria.
- Prevención de doble envío.
- Confirmación si se perderán cambios.

### Detalle

Debe incluir:

- Estado actual de la entidad.
- Metadatos importantes.
- Acciones permitidas por rol.
- Historial o auditoría si aplica.

### Comportamientos exigidos por las reglas de negocio

Las reglas completas están en el [PRD.md](PRD.md) (sección 5 y RN-1 a RN-6).

- **Panel del proveedor:** reúne en una sola vista sus invitaciones y licitaciones activas, de todas las organizaciones.
- **Vista previa de invitación:** muestra mandante, folio, nombre, tipo, descripción, fechas límite y la lista de documentos exigidos, con las acciones "Aceptar invitación" y "Declinar participación".
- **Avance de la postulación:** muestra el porcentaje de cumplimiento. "Enviar postulación" queda bloqueado hasta tener el 100 % de los documentos obligatorios, y al enviar pide confirmar la declaración de responsabilidad.
- **Riesgo temprano:** el panel del `GESTOR` alerta si faltan 48 horas para el cierre de recepción y un proveedor tiene un avance bajo.
- **Revisión de documentos:** el comentario es obligatorio al observar o rechazar, y opcional al aprobar. Al revisar una versión nueva siguen visibles la anterior y su comentario.
- **Firma digital detectada:** se puede mostrar como etiqueta informativa; nunca equivale a una aprobación.
- **Cargo del trabajador:** se muestra como dato informativo, distinto de su rol.
- **Solo lectura:** el `AUDITOR` y toda licitación `ADJUDICADA`, `DESIERTA` o `CANCELADA` se presentan sin acciones de edición.

## 8. Estados obligatorios

Cada pantalla o componente conectado a datos debe especificar:

- `loading`
- `empty`
- `error`
- `success`
- `forbidden`
- `offline` si aplica

Todo flujo crítico debe definir, como mínimo:

- **Vacío:** explica por qué no hay datos y ofrece la acción siguiente.
- **Carga:** muestra que la acción está en curso y evita repetirla.
- **Error:** dice qué pasó y cómo continuar, sin perder lo ingresado.

## 9. Checklist de diseño antes de implementar

- [x] Hay tokens definidos para color, tipografía, espaciado y radios.
- [x] Los layouts principales están definidos.
- [x] Cada flujo crítico tiene estado vacío, carga y error.
- [x] Las acciones destructivas tienen confirmación.
- [x] Los formularios tienen validación y mensajes claros.
- [x] Los componentes complejos usan librerías headless cuando corresponde.
- [x] La navegación por teclado fue considerada.
- [x] El diseño móvil/escritorio está especificado según prioridad del producto.
