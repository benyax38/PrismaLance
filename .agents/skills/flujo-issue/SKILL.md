---
name: flujo-issue
description: Lleva un cambio de PrismaLance por el flujo del equipo - convierte una funcionalidad o historia de usuario en un issue que cumple INVEST, crea su rama con un ADR y, al terminar, abre el pull request para que lo revise otro integrante. Usar cuando alguien pida crear un issue, empezar una historia de usuario, funcionalidad, bug o tarea, o cerrar el trabajo de un issue con su pull request.
---

# Flujo de un issue

Las reglas están en `docs/DocumentacionLab/Rules.md` (§2 documentos, §7 flujo, §8 tests). Léelas antes de empezar; si algo de aquí las contradice, mandan ellas.

Hay dos momentos. **Empezar**: issue, rama y ADR. **Terminar**: ADR completo y pull request. Si ya existe el issue o la rama, úsalos y continúa desde ahí.

Sirve con cualquier asistente que pueda ejecutar comandos; necesita `git` y GitHub CLI (`gh`).

Si el cambio solo toca `docs/` o las carpetas de skills (`.agents/skills/` y `.claude/skills/`), avisa que no necesita este flujo y pregunta si lo quieren igual.

## Empezar

1. Ejecuta `gh auth status` y `git status`. Si `gh` no tiene sesión, pide a la persona que ejecute `gh auth login`. Si hay cambios sin commit, pregunta qué hacer con ellos; no los descartes.
2. Busca duplicados: `gh issue list --state all --search "<palabras clave>"`.
3. Reúne el contexto: lee el requerimiento en `PRD.md`, los documentos de la §2 que toque el cambio y el código afectado.
4. Revisa la historia contra INVEST:

   | Criterio | Se cumple si | Si no se cumple |
   | --- | --- | --- |
   | Independiente | Se puede hacer y entregar sin esperar otro issue abierto | Sepárala de la otra, o anota la dependencia y confirma la rama base |
   | Negociable | Dice qué se necesita y deja abierto cómo hacerlo | Quita la solución impuesta, salvo que sea una restricción real |
   | Valiosa | El beneficio es concreto para un rol | Pregunta quién la usa y qué gana |
   | Estimable | Se entiende lo suficiente para calcular su tamaño | Pregunta lo que falta |
   | Pequeña | Cabe en una rama y un pull request fácil de revisar | Propón cómo dividirla y pregunta con cuál parte seguir |
   | Testeable | Cada criterio se puede comprobar con un sí o un no | Cambia lo vago ("rápido", "fácil") por un resultado observable |

   Busca primero en el repositorio lo que falte. Lo que no esté ahí, pregúntaselo a la persona: usa la herramienta de preguntas de tu entorno (`AskUserQuestion` o la equivalente) y, si no hay ninguna, pregunta en el chat y espera la respuesta. Haz pocas preguntas, juntas y con opciones cuando se pueda.

   No inventes requerimientos ni criterios. No crees el issue mientras falle un criterio; si nadie puede responder, entrega el borrador y las preguntas pendientes. Si la persona decide seguir igual, anótalo en el issue.
5. Redacta el issue con estas cinco secciones:

   ```markdown
   ## Historia
   Como [rol], quiero [acción] para [beneficio].

   ## Criterios verificables
   - [ ] Dado [situación], cuando [acción], entonces [resultado observable].

   ## Dónde está el contexto
   - Requerimiento: RF-XX (`docs/DocumentacionLab/PRD.md`)
   - Documentos, código e issues relacionados, con su ruta o número.

   ## Qué no se toca
   - Lo que queda fuera de este issue y no debe cambiar.

   ## Cómo se sabe que funciona
   - Las pruebas de la §8 y los pasos manuales, con el resultado esperado.
   ```

   Incluye el caso feliz y al menos uno de error en los criterios. Si no hay un RF asociado, dilo en esa línea. Enlaza solo rutas que hayas comprobado. En un bug, agrega a la historia el comportamiento actual y el esperado.
6. Guarda el texto en un archivo temporal fuera del repositorio y crea el issue:

   ```bash
   gh issue create --title "<título>" --body-file <archivo> --assignee @me
   ```

7. Crea la rama enlazada al issue, con el número que devolvió el paso anterior:

   ```bash
   gh issue develop <issue> --base <base> --name <tipo>/<issue>-<nombre> --checkout
   ```

   `<base>` es `Development`, salvo que la persona pida otra rama, por ejemplo si el cambio depende de un trabajo que aún no se fusiona. Si parece depender de otra rama y no lo dijo, pregúntale.

   `<tipo>` es `feature` (historia de usuario), `fix` (bug) o `chore` (tarea técnica). `<nombre>` va corto, en minúsculas, sin tildes ni espacios: `feature/12-subir-documento`.
8. Crea en esa rama el ADR (Architecture Decision Record) del issue, `docs/Adr/<NNN>-<nombre>.md`. Para el número, mira también las ramas de los demás y usa el siguiente al mayor:

   ```bash
   git fetch origin
   git log --remotes --name-only --format= -- docs/Adr
   ```

   ```markdown
   # ADR-<NNN>: <título>

   Estado: en curso (<AAAA-MM-DD>). Issue: #<issue>

   ## Contexto
   Qué problema había y por qué se hizo el cambio.

   ## Decisión
   Qué se hizo, cómo funciona y qué alternativas se descartaron.

   ## Consecuencias
   + Lo que mejora.
   - Lo que cuesta, los riesgos y lo que queda pendiente.

   ## Validación
   Qué se probó, con qué resultado, y qué no se probó.
   ```

   Por ahora completa el contexto y la decisión prevista, con sus alternativas; en las otras secciones escribe "Pendiente". Haz commit solo de ese archivo y sube la rama con `git push -u origin HEAD`, para que los demás vean que el número está ocupado.
9. Entrega el enlace del issue, el nombre de la rama y la ruta del ADR. Si también pidieron el cambio, impleméntalo en esa rama; si no, detente aquí.

## Terminar

Solo cuando la persona diga que el trabajo está listo, o cuando haya pedido el flujo completo y el cambio ya esté validado.

1. Comprueba que estás en la rama del issue. Lee el issue (`gh issue view <issue>`) y el cambio completo contra la rama base (`origin/<base>`), incluido lo que falte por commitear. Si un criterio no se cumple, dilo antes de seguir.
2. Ejecuta las validaciones que correspondan según §8. Si algo falla, no abras el pull request: informa el error.
3. Completa el ADR de la rama con lo que se hizo de verdad: corrige la decisión si cambió, llena las consecuencias y la validación, y pasa el estado a `propuesta`. Si la rama no tiene ADR, créalo como en el paso 8 de Empezar. Si otra rama ya usa ese número, cambia el tuyo por el siguiente libre.

   Escribe solo lo que muestran el cambio y las pruebas. Actualiza también los documentos que indique la §3.
4. Revisa `git status` y agrega los archivos por su nombre, no con `git add .`. No subas `.env`, claves ni cambios ajenos al issue. Haz commits pequeños y descriptivos en español y sube la rama con `git push -u origin HEAD`.
5. Si la persona no dijo quién revisa, pregúntale. Debe ser un integrante distinto del autor; sus usuarios salen de `gh api repos/{owner}/{repo}/collaborators --jq ".[].login"`.
6. Abre el pull request a nombre de la cuenta con sesión en `gh`, hacia la misma rama base de la que salió, con el texto en un archivo temporal fuera del repositorio:

   ```bash
   gh pr create --base <base> --title "<título>" --body-file <archivo> --assignee @me --reviewer <usuario>
   ```

   ```text
   Issue: #<issue>

   ## Qué cambió
   ## Cómo se validó
   ## A tener en cuenta

   Detalle: docs/Adr/<NNN>-<nombre>.md
   ```

7. Entrega el enlace del pull request, quién lo revisa y lo que quedó sin probar.

## Límites

- No apruebes ni fusiones pull requests, no cierres el issue y no borres la rama: eso ocurre después de la revisión de un integrante.
- No hagas push directo a `main` ni uses `--force`. A `Development`, solo en la excepción de documentación de la §7.
