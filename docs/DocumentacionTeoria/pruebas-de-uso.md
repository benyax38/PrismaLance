# Pruebas de uso — Grupo N — Desafío: <nombre>

Este archivo va en `docs/pruebas-de-uso.md` del repositorio. Es el primer criterio del componente
**Validación de la solución (25 %)** de la PEP 2 («Pruebas de uso», 8 %), y lo que más pesa de ese
componente. Se entrega con todo lo demás el **viernes 15 de enero de 2027, 23:59** (etiqueta
`pep2`).

**Qué es una sesión de prueba:** una persona del segmento (quien usaría el producto en la pyme)
recorre el **producto desplegado** siguiendo tareas que el equipo escribió **antes**, mientras el
equipo observa **sin ayudar**. Puede ser presencial o por videollamada con pantalla compartida.
Sirven las personas que entrevistaron en la Fase 1: ya conocen el problema.

**Lo que pide la rúbrica para la banda de 7,0:** cinco o más sesiones con personas del segmento,
tareas escritas antes, un registro por sesión y al menos dos cambios al producto que salieron de
las pruebas, cada uno con su issue.

**Reglas:**
- Compañeros de curso, familia y amigos sirven para ensayar el guion, pero **no cuentan** como
  sesiones del segmento. La excepción es quien pertenece al segmento (un familiar dueño de un
  restaurante, si el producto es para restaurantes): cuenta, y se declara.
- Sin datos personales: cada sesión con su código `[U-NN]`, rubro y cargo. Nada de nombres, RUT,
  correos ni grabaciones con caras en el repositorio.
- La cuenta usada en la prueba tiene datos ficticios o del propio participante, nunca datos de
  otra pyme.
- Las sesiones que salieron mal se registran igual. Son las que más enseñan.

## El guion (se escribe antes de la primera sesión)

**Objetivo de las pruebas:** qué quieren averiguar (ej.: si una encargada de RR.HH. llega sola a
publicar una semana de turnos y entiende la alerta de horas).

**Cómo se introduce** (el mismo texto en todas las sesiones): «Lo que se prueba es el producto,
no a la persona. Ayuda mucho pensar en voz alta mientras se usa. Si algo no se entiende, es un
problema del producto, y eso es justo lo que buscamos».

**Tareas** (en el orden del camino al valor, sin decir dónde hacer clic). Se leen al
participante tal como están escritas:

| N.º | Tarea, como se le dice al participante | Qué cuenta como lograda | Tiempo máximo |
|---|---|---|---|
| 1 | Ej.: «Entrar con la cuenta de prueba» | Llega al panel principal | 3 min |
| 2 | Ej.: «Cargar la lista de trabajadores de este archivo» | Ve a los trabajadores en la tabla | 5 min |
| 3 | Ej.: «Armar los turnos de la próxima semana y publicarlos» | Semana publicada (evento registrado) | 10 min |
| 4 | Ej.: «Revisar si alguien pasa del límite de horas» | Identifica a la persona marcada | 2 min |

**Preguntas al final** (abiertas, iguales para todos):
1. ¿Qué fue lo más difícil?
2. ¿Qué se usa hoy en la empresa para esto, y cómo se compara?
3. Si esto costara [precio de `pricing.md`] al mes, ¿lo pagarían? ¿Por qué?
4. Si ya no se pudiera usar, ¿cuánto se echaría de menos? (mucho, algo, nada; la pregunta de Sean
   Ellis de la clase 19)

## Registro por sesión

Una sección por sesión, completada el mismo día.

### [U-01] — fecha — rubro y tamaño de la pyme — cargo del participante

- **Formato:** presencial / videollamada
- **¿Pertenece al segmento?** sí / no (si es del entorno del equipo, decirlo)
- **Llegó a la acción de valor:** sí, sin ayuda / sí, con ayuda / no
- **Tareas:**

| Tarea | Lograda | Tiempo | Dónde se trabó o qué dijo |
|---|---|---|---|
| 1 | | | |
| 2 | | | |
| 3 | | | |
| 4 | | | |

- **Respuestas a las preguntas finales:** …
- **Lo más importante que observamos:** …

### [U-02] — …

(repetir)

## Síntesis

**Sesiones con personas del segmento:** … (y … del entorno del equipo, aparte)

**Llegaron a la acción de valor sin ayuda:** … de …

| Problema observado | En cuántas sesiones | Gravedad (bloquea / molesta / menor) | Qué hicimos | Issue o PR |
|---|---|---|---|---|
| | … de … | | | #… |
| | | | | |

**Lo que las pruebas confirmaron o desmintieron** de la propuesta de valor y de
`unit-economics.md` (disposición a pagar, tamaño del cliente, tiempo de carga inicial): …

## Cambios al producto que salieron de las pruebas

Al menos dos, cada uno con su issue y el pull request que lo resolvió.

| Cambio | Sesiones que lo motivaron | Issue | Pull request | ¿Se volvió a probar? |
|---|---|---|---|---|
| | [U-NN], [U-NN] | #… | #… | |
| | | | | |
