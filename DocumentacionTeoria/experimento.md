# Experimento — Grupo N — Desafío: <nombre>

Se escribe en la clase 09 (martes 20 de octubre) y queda en el repositorio antes de salir de la
sala. El experimento tiene que **terminar a más tardar el martes 3 de noviembre**, para llevar el
resultado a la PEP 1 (martes 10 de noviembre).

**Regla:** el criterio de éxito se escribe antes de empezar y no se cambia después.

## Nuestros supuestos

Todo lo que tiene que ser cierto para que el proyecto funcione. Marquen de qué tipo es cada uno
y cuánta evidencia tienen hoy (conversaciones E-NN, fuentes).

| Supuesto | Tipo (deseable / factible / viable) | Importancia (alta / media / baja) | Evidencia que tenemos hoy |
|---|---|---|---|
| Existe un segmento de empresas que participa recurrentemente en licitaciones privadas, sufre problemas suficientemente costosos de gestión documental y seguimiento, y está dispuesto a pagar por una plataforma especializada | deseable y viable | alta | En E-02 se comprueba la existencia de una empresa que tiene problemas con el manejo y seguimiento de documentos en licitaciones. En E-03 se justifica el interés de un potencial cliente, a pesar de que no se determina si está dispuesto a pagar, si se identifica que la propuesta de solución tiene un valor para su problemática |
| Las empresas pierden control (trazabilidad) sobre el proceso de licitaciones, ya que los datos se encuentran dispersos en planillas descentralizadas, correos o la nube | deseable | alta | En E-04, la entrevistada indica que la herramienta actual utilizada para el manejo de documentos es la de unidades compartidas de Google Drive |
| El equipo comercial pierde tiempo valioso revisando correos, confirmando versiones y haciendo reuniones de reporte de estados | deseable | media | En E-04 se indicó la modalidad de trabajo mediante Google Drive depende demasiado del personal y dificulta el seguimiento automatizado, lo cual indica que el proceso podría ser más eficiente |
| Fechas críticas del proceso de licitación se pasan por alto debido a la falta de alertas personalizadas | deseable | media | En E-04 se menciona la importancia de tener alertas de vencimiento de plazos en las distintas fases del proceso de licitación |
| Los equipos de asistencia comercial están dispuestos a abandonar su método actual de trabajo y pasar a una plataforma SaaS de gestión de documentos | deseable | baja | Tanto en E-03 como en E-04 se identificó un interés por el uso de la propuesta |
| Las empresas enfrentan un impacto económico real, como pérdida de ingresos por quedar fuera de las bases en el caso de un oferente o pérdidas económicas, debido a una mala elección de proveedor en caso del demandante | deseable | media | - |
| La falta de una plataforma centralizada genera estrés y sobrecarga laboral en los equipos comerciales y de proyectos, a medida que se acercan las fechas de cierre en Mercado Público | deseable | baja | En E-04 se mencionaron varios de los problemas que genera la metodología de trabajo actual con Google Drive, se asume estrés y sobrecarga como efectos de los problemas |
| La jefatura encargada de licitaciones está dispuesta a optar por el uso de la plataforma, y la gerencia general está dispuesta a pagar por ella | viable | alta | - |
| El manejo de datos y documentos clave se encuentra expuesto frente a accesos no autorizados con el método de trabajo actual | deseable | media | - |
| Las leyes y normativas permiten el uso y manejo de información confidencial en una plataforma SaaS externa | factible | alta | - |

## El supuesto más riesgoso

- **Supuesto:** Existe un segmento de empresas que participa recurrentemente en licitaciones privadas, sufre problemas suficientemente costosos de gestión documental y seguimiento, y está dispuesto a pagar por una plataforma especializada.
- **Por qué es el más riesgoso:** Es el más riesgoso, debido a que si no existen empresas que trabajen con licitaciones dispuestas a cubrir los costos extras que implican la implementación de una plataforma, no existe negocio para el producto y no tendría sentido sustentar su desarrollo. También existe la posibilidad de que utilicen herramientas como ERPs que ya cuenten con módulos para el tipo de gestión que buscamos realizar, lo cual hunde el proyecto. Actualmente no contamos con numerosa evidencia que nos permita concluir que el supuesto es verdadero.

## Tarjeta de prueba

- **Creemos que:** Los equipos de asistencia comercial y proyectos están dispuestos a abandonar sus planillas descentralizadas a cambio de una plataforma de gestión documental que centralice archivos, firmas y aprobaciones en un historial inmutable y trazable.
- **Para verificarlo, haremos:** Maqueta en entrevista / Página de aterrizaje. (Crearemos un prototipo visual de la plataforma que muestre un tablero visual para controlar trazabilidad de estados, fechas, responsables y aprobaciones de cada licitación. También se considera recolectar opiniones mediante un formulario de consultas).
- **Y mediremos:** Cuántos entrevistados muestran interés hacia el producto dejando su correo corporativo, o cuántos entrevistados se comprometen a participar en una prueba piloto gratuita.
- **Tenemos razón si:** Al menos 3 de 5 empresas contactadas en el plazo de dos semanas solicitan acceso a la prueba piloto o dejan sus datos en la página de aterrizaje (formulario).

## Plan

| Qué hay que hacer | Quién | Para cuándo |
|---|---|---|
| Diseño e implementación de maqueta visual de la plataforma SaaS con las funcionalidades a evaluar | Martín Alvayay | 21 al 24 de octubre |
| Configurar la página de aterrizaje / formulario o preparar el guión de la entrevista de validación | Fernando Carmona, Jose Ceardi y Benjamín Sandoval | 25 de octubre |
| Contactar a entrevistados anteriores y nuevos posibles interesados para mostrar el prototipo | Todo el equipo | 26 al 31 de octubre |
| Medir las métricas de acción (registros o compromisos de uso) | Todo el equipo | 2 de noviembre |

- **Fecha de inicio:** 20 de octubre
- **Fecha de cierre:** Martes 3 de noviembre
- **Costo estimado:** Se estima un total de 16 horas de trabajo del equipo considerando 10 horas de diseño e implementación, 1 horas de desarrollo de guión y formulario, 4 horas de contacto, considerando el desarrollo de los correos a enviar y 30 minutos por entrevista (x5) y 1 hora para medición de métricas. $0 en dinero (se utilizarán herramientas de diseño e implementación gratuitas tanto para la maqueta como para el desarrollo del formulario).

> Construyan lo mínimo para medir. Si el experimento necesita software, que sea lo justo: la
> construcción del producto empieza el 17 de noviembre.

> Si piden correos u otros datos de personas, digan para qué los van a usar, no los usen para
> otra cosa y bórrenlos si se los piden. Si el experimento simula algo que todavía no existe
> (mago de Oz, puerta falsa), expliquen la verdad a quien lo pida.

## Tarjeta de aprendizaje

Se llena cuando el experimento termina, sin cambiar el criterio de arriba.

- **Creíamos que:** Los equipos de asistencia comercial y proyectos están dispuestos a abandonar sus planillas descentralizadas a cambio de una plataforma de gestión documental que centralice archivos, firmas y aprobaciones en un historial inmutable y trazable.
- **Observamos:** De momento 3 de 3 potenciales clientes han entregado una respuesta positiva frente al producto ante la pregunta número 11 del formulario: ¿Estaría interesado/a en conocer o evaluar una herramienta enfocada exclusivamente en mantener la trazabilidad documental de las licitaciones? 2 respuestas fueron "Tal vez, dependiendo de sus características y 1 con un "Sí" absoluto.
- **De eso aprendimos que:** Hay señales de que el negocio que corresponde a nuestro supuesto más riesgoso existe, aunque aún no es posible afirmarlo dada la baja cantidad de entrevista.
- **Por lo tanto, vamos a:** Perseverar y continuar haciendo una búsqueda activa de entrevistas que nos permitan validar el problema y descubrir cuáles son las funcionalidades que le entregarían un valor a los futuros clientes.
