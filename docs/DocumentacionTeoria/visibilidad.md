# Visibilidad en buscadores y motores de IA — Grupo N — Desafío: <nombre>

Este archivo es **opcional** y va en `docs/visibilidad.md` del repositorio. No es un componente
nuevo de la PEP 2: alimenta el criterio **Salida al mercado** (7 %) del componente **Validación
de la solución**, a través de `docs/go-to-market.md` (la búsqueda como canal) y de
`competencia.md` (los competidores que nombran los motores). Se trabajó en la clase 21 (SEO y
GEO, martes 29 de diciembre). Si prefieren no crear el archivo, la línea base puede ir como
sección de `go-to-market.md`.

**Advertencia:** un dominio nuevo no va a traer clientes por búsqueda antes del 15 de enero. Este
archivo sirve para dos cosas que sí pesan ahora: que la pyme que los busca encuentre una página
creíble, y saber a quién recomiendan hoy los motores en su nicho.

**Regla:** las preguntas salen de las entrevistas (`[E-NN]`), no de la imaginación del equipo ni
del agente. Anoten lo que vieron, con fecha, aunque no les guste.

## 1. Las cinco preguntas de su cliente

Como las formularía su cliente, con sus palabras (no las del equipo).

| N.º | Pregunta | De qué entrevista sale |
|---|---|---|
| Q1 | | [E-NN] |
| Q2 | | [E-NN] |
| Q3 | | [E-NN] |
| Q4 | | [E-NN] |
| Q5 | | [E-NN] |

## 2. Línea base (fecha: ____)

Cada pregunta en tres motores, en ventana privada y sin sesión iniciada si se puede. **No usen su
propio agente de programación**: tiene el repositorio en contexto y no mide nada.

| Pregunta | Motor | ¿A quién nombra o cita? | ¿Aparecen ustedes? | ¿Competidor que no tenían? |
|---|---|---|---|---|
| Q1 | Google (resumen de IA) | | sí / no | |
| Q1 | ChatGPT | | | |
| Q1 | Gemini o Perplexity | | | |
| Q2 | … | | | |

**Lo que aprendieron** (dos o tres líneas): quién domina las respuestas, qué tipo de fuente citan
(medios, comparadores, sitios del Estado, foros), qué competidor nuevo pasa a `competencia.md`.

## 3. La prueba de la pyme que los busca

| Prueba | Resultado | Fecha |
|---|---|---|
| Buscar el nombre del producto en Google: ¿aparece su sitio? | | |
| `curl -s https://su-dominio | less`: ¿el HTML trae texto propio, o solo `<div id="root">`? | | |
| ¿La pestaña dice el nombre del producto, o «Vite + React»? | | |
| Pegar la URL en WhatsApp o LinkedIn: ¿se ve título, descripción e imagen propios? | | |
| Prueba del párrafo suelto: ¿algún párrafo de la página responde una de las cinco preguntas por sí solo? | | |

## 4. Lo que cambiaron

Cada cambio con su issue, como el resto del trabajo.

| Cambio | Issue | Fecha |
|---|---|---|
| Ej.: página de inicio prerenderizada con el párrafo de tres líneas | #NN | |
| Ej.: `robots.txt` y `sitemap.xml`; dominio verificado en Search Console | #NN | |
| | | |

## 5. Segunda medición (13 de enero)

Las mismas preguntas, los mismos motores. Pasar de cero a una mención es evidencia; seguir en
cero también es un dato y se reporta así.

| Pregunta | Motor | ¿Cambió algo respecto de la línea base? |
|---|---|---|
| Q1 | | |
| … | | |

## 6. ¿Llegó alguien por búsqueda?

Si registran el canal de origen en el evento de registro (`cuenta.creada` con
`props: {"canal": "busqueda"}`), anoten aquí cuántas cuentas del segmento llegaron por búsqueda y
cuántas de ellas llegaron a la acción de valor. Visitas a la página no cuentan como tracción.

| Canal | Cuentas creadas | Del segmento | Llegaron a la acción de valor |
|---|---|---|---|
| búsqueda | | | |
| contacto directo | | | |
| … | | | |
