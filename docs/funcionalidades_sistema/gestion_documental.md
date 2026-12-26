# Gestión Documental, Versionado y Trazabilidad — TenderSecure

> Documento funcional de reglas de negocio. Define cómo se configuran, cargan, validan, versionan, firman y auditan los documentos a lo largo de una licitación privada, garantizando integridad de origen y protección al mandante ("Día Cero").

---

## 1. Principios de gestión documental

1. **Integridad de origen:** Únicamente el `PROVEEDOR` puede subir archivos a su expediente. Ningún usuario interno (`ADMIN`, `GESTOR`, `REVISOR` ni `AUDITOR`) puede cargar ni reemplazar documentos en nombre de un oferente.
2. **Inmutabilidad absoluta de versiones:** Cada carga crea una nueva versión (`v1`, `v2`, `v3`...). Las versiones anteriores **nunca se sobrescriben ni se eliminan**, preservando el respaldo histórico completo ante auditorías o disputas.
3. **Validación en dos capas:** La plataforma automatiza la **higiene técnica y el control de vigencias** al momento de subir, pero la **validez legal y de contenido** la confirma siempre un `REVISOR` humano.
4. **Cadena de custodia completa:** Cada carga, declaración, visualización, descarga, revisión o vencimiento genera evidencia inmutable en la bitácora de auditoría.

---

## 2. Estructura lógica del documento (3 niveles)

Para evitar sobrescrituras y mantener trazabilidad granular, la gestión documental opera en tres niveles relacionados:

1. **Requisito documental (definido por el `GESTOR` en la licitación):**
   - Nombre y descripción de lo que se exige.
   - **Obligatoriedad ("Día Cero"):** indica si bloquea el envío y la habilitación de la postulación.
   - **Control de vigencia:** indica si exige fecha de vencimiento y, opcionalmente, una fecha mínima de validez requerida (por defecto, la fecha de cierre de recepción).
   - **Firma externa:** indica si el documento debe venir firmado externamente (ej. notaría, certificado oficial o FEA externa).
   - **Formatos permitidos:** por defecto PDF (y opcionalmente imágenes PNG/JPG).
   - **Revisor asignado (opcional):** trabajador interno específico responsable de validar este requisito. Si no se asigna, puede revisarlo cualquier responsable de la licitación.

2. **Documento de la postulación (el "casillero" del proveedor):**
   - Vincula una `Postulación` con un `Requisito documental`.
   - Mantiene el **estado actual** del requisito (`PENDIENTE`, `CARGADO`, `OBSERVADO`, `APROBADO`, `RECHAZADO`, `VENCIDO`) y apunta siempre a la **versión vigente** más reciente.

3. **Versiones del documento (inmutables):**
   - Cada archivo subido por el proveedor genera una versión numerada secuencialmente (`v1`, `v2`...).
   - Registra: nombre original del archivo, peso, formato, huella criptográfica única (hash de integridad), fecha de vigencia declarada (si aplica), usuario que subió y fecha/hora exacta.
   - Cada veredicto de revisión (observación, aprobación o rechazo) queda vinculado a una **versión específica**, no de forma genérica al requisito.

---

## 3. Validación en dos capas

### Capa 1: Filtros automáticos de higiene técnica (al momento de subir)

Antes de aceptar un archivo en la bóveda, el sistema ejecuta validaciones automáticas y rechaza la carga de inmediato si incumple cualquiera de estas reglas:

- **Peso mínimo y máximo:** rechaza archivos vacíos (`0 bytes`), por debajo del umbral mínimo razonable (`< 5 KB`) o que superen el límite máximo permitido (`20 MB`).
- **Formato real e integridad:** verifica que el archivo corresponda realmente a un formato permitido (no un archivo vacío o de texto renombrado a `.pdf`), que no esté corrupto y que **no esté protegido con contraseña**.
- **Estructura mínima:** en archivos PDF, verifica que contenga al menos 1 página válida.
- **Bloqueo de duplicados exactos:** impide subir exactamente el mismo archivo (misma huella de integridad) en dos o más requisitos distintos dentro de la misma postulación.
- **Vigencia declarada:** si el requisito exige fecha de vigencia, el proveedor debe declararla obligatoriamente al subir. El sistema rechaza la carga si la fecha ya expiró o si vence antes de la fecha mínima exigida por el requisito.

### Capa 2: Validación humana (etapa de evaluación o revisión temprana)

El `REVISOR` asignado (o un responsable interno habilitado) verifica manualmente:

- Que el documento corresponda al RUT del oferente y al requisito solicitado.
- Que la **fecha de vigencia declarada** por el proveedor coincida con la fecha impresa en el archivo (si discrepa, se marca `OBSERVADO` o `RECHAZADO`).
- Que cuente con las firmas externas, timbres o códigos de verificación exigidos cuando el requisito así lo indique.

---

## 4. Manejo de firmas y declaraciones

El sistema distingue tres escenarios de firma conforme a la operación real de licitaciones privadas:

| Escenario                                                                                                                                        | Tratamiento en TenderSecure                                                                                                                                                                                                                                                    |
| :----------------------------------------------------------------------------------------------------------------------------------------------- | :----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| **Documentos con firma externa** _(certificados oficiales, escrituras, boletas de garantía, anexos con FEA/notaría)_                             | El proveedor sube el archivo ya firmado externamente. El `REVISOR` valida manualmente su autenticidad. El sistema puede mostrar una etiqueta informativa si detecta firma digital embebida, pero **nunca** aprueba el documento de forma automática.                           |
| **Firma Electrónica Simple (FES) / Aceptación trazable nativa** _(aceptación de bases, declaración de responsabilidad al enviar la postulación)_ | Se realiza mediante confirmación autenticada dentro de la plataforma. El sistema registra de forma inmutable la identidad del usuario, RUT de la empresa, correo, fecha/hora exacta, origen de sesión y la huella de integridad de los documentos incluidos en la declaración. |
| **Firma Electrónica Avanzada (FEA) nativa**                                                                                                      | **Fuera de alcance.** La plataforma no emite ni gestiona certificados de FEA propios; si un requisito exige FEA, se maneja como documento con firma externa.                                                                                                                   |

---

## 5. Ciclo de vida y estados de un documento

```text
PENDIENTE ──► CARGADO ──┬──► APROBADO ──► (expira antes de adjudicar) ──► VENCIDO
                ▲       ├──► OBSERVADO ──► (proveedor sube v2) ──► CARGADO
                │       ├──► RECHAZADO (definitivo)
                │       └──► VENCIDO (expira antes de revisión)
                │                                                      │
                └────────────── (proveedor sube renovación v2) ◄───────┘
```

| Estado          | Significado                                                                                                                                       | Reglas y transiciones permitidas                                                                                                                                                             |
| :-------------- | :------------------------------------------------------------------------------------------------------------------------------------------------ | :------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| **`PENDIENTE`** | Requisito sin archivo cargado.                                                                                                                    | El `PROVEEDOR` sube `v1` y pasa a `CARGADO`. Si es obligatorio ("Día Cero"), bloquea el envío de la postulación.                                                                             |
| **`CARGADO`**   | Archivo recibido (superó filtros técnicos y vigencia), esperando revisión humana.                                                                 | Mientras la postulación esté en `EN_CARGA`, el proveedor puede reemplazarlo subiendo una nueva versión (`v2`). Una vez enviada la postulación, queda congelado para evaluación.              |
| **`OBSERVADO`** | El `REVISOR` detectó un problema **subsanable** (ej. página faltante, archivo borroso, fecha declarada incorrecta) y dejó comentario obligatorio. | Vuelve a bloquear la habilitación ("Día Cero"). Habilita al `PROVEEDOR` a subir una nueva versión dentro del plazo de subsanación, pasando nuevamente a `CARGADO`.                           |
| **`APROBADO`**  | Validado por el `REVISOR` asignado (o por un responsable habilitado si no tenía revisor específico).                                              | Queda **inmutable** (no admite nuevas versiones del proveedor). Solo puede salir de este estado automáticamente si expira su vigencia (`VENCIDO`).                                           |
| **`RECHAZADO`** | Invalidado de forma **definitiva** por el `REVISOR` con motivo obligatorio (ej. documento adulterado o perteneciente a otra empresa).             | **No permite subsanación** ni nuevas versiones. Si el requisito es obligatorio, impide habilitar la postulación y deriva en `DESCALIFICADA`.                                                 |
| **`VENCIDO`**   | Estado automático por reloj cuando un documento `CARGADO` o `APROBADO` supera su fecha de vigencia antes de la adjudicación.                      | Bloquea inmediatamente la habilitación/adjudicación, alerta al `PROVEEDOR` y al `GESTOR`, y habilita la carga de una versión renovada si el proceso sigue abierto o en plazo de subsanación. |

---

## 6. Reglas de subsanación y vencimientos

1. **Subsanación acotada:** Un proveedor solo puede subir nuevas versiones tras el envío inicial cuando el documento está en estado `OBSERVADO` o `VENCIDO`, y únicamente mientras la licitación se encuentre dentro del plazo de evaluación/subsanación.
2. **Historial de revisiones por versión:** Si `v1` fue `OBSERVADO` y el proveedor sube `v2`, el revisor evalúa `v2` manteniendo visible el historial de `v1` y el comentario previo para confirmar que se corrigió el reparo.
3. **Vencimiento previo a la adjudicación:** Si un documento obligatorio pasa a `VENCIDO` mientras la postulación estaba `HABILITADA`, la postulación pierde automáticamente el estado `HABILITADA` (vuelve a `CON_OBSERVACIONES`) hasta que se cargue y apruebe una versión vigente.

---

## 7. Trazabilidad y eventos obligatorios de auditoría

Para garantizar cadena de custodia completa ante auditorías internas o disputas, el sistema registra automáticamente cuatro tipos de evidencia:

- **Evidencia de carga:** usuario proveedor, RUT, versión generada, peso, fecha de vigencia declarada, huella de integridad del archivo y fecha/hora.
- **Evidencia de firma simple / declaración:** confirmación de envío y declaración de responsabilidad vinculada a las huellas de integridad de las versiones vigentes en ese instante.
- **Evidencia de acceso (confidencialidad):** cada visualización o descarga de una versión por parte de un `GESTOR`, `REVISOR` o `AUDITOR`, registrando quién accedió, su rol, su cargo y cuándo.
- **Evidencia de decisión y vencimiento:** cada veredicto (`OBSERVADO`, `APROBADO`, `RECHAZADO`) con usuario, rol, cargo, versión evaluada y comentario, así como todo paso automático a `VENCIDO`.
