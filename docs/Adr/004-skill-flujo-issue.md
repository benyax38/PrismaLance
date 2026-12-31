# ADR-004: Skill para el flujo de issues y pull requests

Estado: propuesta (2026-12-30). Issue: #10

## Contexto

El flujo del equipo (issue, rama, pull request y aprobación) está en `Rules.md` §7, pero cada integrante lo hacía a mano. Los nombres de las ramas no seguían el formato acordado y dos ramas llegaron a usar el mismo número de ADR (003).

## Decisión

Agregar el skill `flujo-issue`, que cualquier integrante puede pedirle a su asistente de IA:

- **Al empezar:** revisa que la historia cumpla INVEST y pregunta lo que falte. Luego crea el issue con cinco secciones (historia, criterios verificables, contexto, qué no se toca y cómo se sabe que funciona) y su rama, por defecto desde `Development`. Se puede pedir otra rama base si el cambio depende de un trabajo que aún no se fusiona; el pull request vuelve a esa misma rama.
- **ADR:** se crea y se sube al iniciar la rama, con el contexto y la decisión prevista. Así la decisión queda escrita antes del cambio y el número queda a la vista de los demás.
- **Al terminar:** completa el ADR con lo que se hizo y abre el pull request a nombre de la cuenta con sesión en `gh`, con otro integrante como revisor.
- **Ubicación:** las instrucciones están en `.agents/skills/flujo-issue/SKILL.md`, la carpeta común que leen varios asistentes. Claude Code busca en `.claude/skills/`, así que ahí hay un archivo corto que apunta al primero. Se descartó un enlace simbólico porque en Windows puede fallar al clonar.
- **Otros asistentes:** si uno no detecta skills, basta con pedirle que lea ese archivo y lo siga.

Ejemplos: "crea un issue para subir documentos con su rama" y "terminé el issue 12, abre el pull request y que lo revise benyax38".

## Consecuencias

+ Todos siguen el mismo flujo, sin importar qué asistente usen.
+ Cada cambio hecho con el skill queda explicado en `docs/Adr/`.
- Cada integrante necesita GitHub CLI (`gh`) instalado y con su sesión iniciada.
- La descripción del skill está en dos archivos; si cambia, hay que actualizar ambos.
- El skill son instrucciones, no un control: la aprobación sigue dependiendo del equipo.
- Dos ramas simultáneas todavía pueden elegir el mismo número de ADR si ninguna se ha subido.
- Crear un issue toma más tiempo, porque no se crea hasta que la historia cumpla INVEST o la persona decida seguir igual.

## Validación

Se crearon con estos mismos comandos el issue #10 y su rama enlazada. La revisión INVEST, las cinco secciones y el ADR al inicio se agregaron después y aún no se han usado en un issue real. El skill no se ha probado en otros asistentes de IA ni en Windows.
