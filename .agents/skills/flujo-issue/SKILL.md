---
name: flujo-issue
description: Lleva un cambio de PrismaLance por el flujo del equipo - crea el issue y su rama desde Development y, al terminar, documenta lo hecho en docs/Adr y abre el pull request para que lo revise un integrante. Usar cuando alguien pida crear un issue, empezar una historia de usuario, bug o tarea, o cerrar el trabajo de un issue con su pull request.
---

# Flujo de un issue

Las reglas están en `docs/DocumentacionLab/Rules.md` (§7 flujo, §8 tests). Léelas antes de empezar; si algo de aquí las contradice, mandan ellas.

Hay dos momentos. **Empezar**: issue y rama. **Terminar**: ADR y pull request. Si ya existe el issue o la rama, úsalos y continúa desde ahí.

Si el cambio solo toca `docs/`, avisa que no necesita este flujo y pregunta si lo quieren igual.

## Empezar

1. Ejecuta `gh auth status` y `git status`. Si `gh` no tiene sesión, pide a la persona que ejecute `gh auth login`. Si hay cambios sin commit, pregunta qué hacer con ellos; no los descartes.
2. Busca duplicados: `gh issue list --state all --search "<palabras clave>"`.
3. Redacta el issue con lo que pidió la persona. Pregunta solo lo que falte y no se pueda deducir; no inventes requerimientos ni criterios.

   ```text
   Como [rol], quiero [acción] para [beneficio].

   Requerimiento: RF-XX (PRD.md)

   Criterios de aceptación:
   - [ ] ...
   ```

   Si no hay un RF asociado, dilo en esa línea. En un bug, describe además el comportamiento actual y el esperado.
4. Guarda el texto en un archivo temporal fuera del repositorio y crea el issue:

   ```bash
   gh issue create --title "<título>" --body-file <archivo> --assignee @me
   ```

5. Crea la rama enlazada al issue, con el número que devolvió el paso anterior:

   ```bash
   gh issue develop <issue> --base <base> --name <tipo>/<issue>-<nombre> --checkout
   ```

   `<base>` es `Development`, salvo que la persona pida otra rama, por ejemplo si el cambio depende de un trabajo que aún no se fusiona. Si parece depender de otra rama y no lo dijo, pregúntale.

   `<tipo>` es `feature` (historia de usuario), `fix` (bug) o `chore` (tarea técnica). `<nombre>` va corto, en minúsculas, sin tildes ni espacios: `feature/12-subir-documento`.
6. Entrega el enlace del issue y el nombre de la rama. Si también pidieron el cambio, impleméntalo en esa rama; si no, detente aquí.

## Terminar

Solo cuando la persona diga que el trabajo está listo, o cuando haya pedido el flujo completo y el cambio ya esté validado.

1. Comprueba que estás en la rama del issue. Lee el issue (`gh issue view <issue>`) y el cambio completo contra la rama base (`origin/<base>`), incluido lo que falte por commitear. Si un criterio no se cumple, dilo antes de seguir.
2. Ejecuta las validaciones que correspondan según §8. Si algo falla, no abras el pull request: informa el error.
3. Escribe `docs/Adr/<NNN>-<nombre>.md`. Para el número, mira también las ramas de los demás y usa el siguiente al mayor:

   ```bash
   git fetch origin
   git log --remotes --name-only --format= -- docs/Adr
   ```

   ```markdown
   # ADR-<NNN>: <título>

   Estado: propuesta (<AAAA-MM-DD>). Issue: #<issue>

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

   Escribe solo lo que muestran el cambio y las pruebas. Actualiza también los documentos que indique la §3.
4. Revisa `git status` y agrega los archivos por su nombre, no con `git add .`. No subas `.env`, claves ni cambios ajenos al issue. Haz commits pequeños y descriptivos en español y sube la rama con `git push -u origin HEAD`.
5. Si la persona no dijo quién revisa, pregúntale. Debe ser un integrante distinto del autor; sus usuarios salen de `gh api repos/{owner}/{repo}/collaborators --jq ".[].login"`.
6. Abre el pull request hacia la misma rama base de la que salió, con el texto en un archivo temporal fuera del repositorio:

   ```bash
   gh pr create --base <base> --title "<título>" --body-file <archivo> --reviewer <usuario>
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
- No hagas push directo a `Development` ni a `main`, ni uses `--force`.
