# ADR 004: Blindaje relacional de Licitaciones, refactorización de Identidad y guía de prueba E2E

## Estado

Aceptado

## Contexto

Tras establecer la estructura base del módulo `licitaciones` y estandarizar la nomenclatura de archivos en el **ADR 003**, se abordaron tres necesidades clave antes de avanzar hacia el módulo de ofertas y carga documental:

1. **Integridad relacional multi-tenant y de adjudicación:** evitar a nivel de base de datos que una invitación cruce licitaciones con empresas mandantes distintas, que se adjudique una licitación a una empresa que no fue previamente invitada o que se ingresen categorías de requisitos sin normalización.
2. **Separación estricta de responsabilidades en `identidad`:** `IdentidadService` ejecutaba directamente transacciones y consultas SQL sobre `*pgxpool.Pool`, dejando `IdentidadRepository` vacío y rompiendo la simetría arquitectónica respecto al módulo `licitaciones`.
3. **Endurecimiento de reglas de dominio, pruebas unitarias y contratos API:** reforzar validaciones de entrada y mensajes de error en `LicitacionService`, sumar tests unitarios puntuales y documentar los endpoints v1 junto con una guía de prueba manual E2E en Postman.

## Decisiones tomadas

### 1. Blindaje de integridad en el esquema SQL (`00002_licitaciones_base.sql`)

Se reforzaron las restricciones estructurales en PostgreSQL editando directamente la migración existente `00002_licitaciones_base.sql` (sin generar un archivo `00003_*.sql` incremental):

- **Consistencia multi-tenant en invitaciones:**
  - Se agregó la restricción `UNIQUE (id, empresa_mandante_id)` en `licitaciones` (`licitaciones_id_mandante_uk`).
  - Se enlazó `licitacion_invitaciones` mediante clave foránea compuesta (`licitacion_inv_mandante_fk`) sobre `(licitacion_id, empresa_mandante_id)` y se mantuvo `licitacion_sin_autoinvitacion` (`empresa_mandante_id <> empresa_proveedora_id`).
- **Garantía de ganador invitado:**
  - Se añadió `licitaciones_ganador_invitado_fk` asegurando que `(id, empresa_adjudicada_id)` exista previamente como `(licitacion_id, empresa_proveedora_id)` en `licitacion_invitaciones`.
  - Se complementó con `licitaciones_adjudicacion_coherente`, exigiendo `empresa_adjudicada_id IS NOT NULL` y `fecha_adjudicacion IS NOT NULL` cuando `estado = 'ADJUDICADA'`.
- **Trazabilidad y normalización:**
  - Incorporación de `actualizado_en` en `licitaciones` y `licitacion_invitaciones` _(nota: actualmente las operaciones que mutan el estado de una invitación no actualizan `actualizado_en` por ausencia de trigger o `SET` explícito en el query, conservando su valor de creación)_.
  - Validación estricta de mayúsculas y longitud en `licitacion_requisitos.categoria` (`categoria = upper(btrim(categoria))`).
  - Inclusión del estado `OFERTA_ENVIADA` en `licitacion_invitaciones` preparando el terreno para el siguiente módulo.

### 2. Refactorización de persistencia en `identidad`

Se extrajo toda la lógica SQL y el manejo transaccional desde `IdentidadService` hacia `IdentidadRepository`:

- **`IdentidadRepository` (`internal/modules/identidad/repository/identidadRepository.go`):**
  - Encapsula la transacción atómica `CreateUserWithCompany` (`usuarios` → `empresas` → `miembros_empresa`), además de `GetAuthByEmail`, `CreateSession`, `ListUsers` y `GetUserByID`.
- **`IdentidadService` (`internal/modules/identidad/service/identidadService.go`):**
  - Recibe `*repository.IdentidadRepository` en lugar de `*pgxpool.Pool`, concentrándose en hashing (`bcrypt`), generación de tokens de sesión (`SHA-256`), validación de UUIDs y reglas de negocio.
- **Inyección de dependencias (`cmd/server/main.go`):**
  - Se actualizó el cableado para instanciar `identidadrepo.NewIdentidadRepository(pool)` y pasarlo a `identidadservice.NewIdentidadService(...)`, homologando el patrón usado en `licitaciones`.

### 3. Endurecimiento de reglas de negocio, errores y tests unitarios en `licitaciones`

- **Validaciones en `LicitacionService`:**
  - Validación estricta de UUIDs en identificadores de entrada, límites de longitud en `titulo` y `descripcion`, validación de `moneda` y `monto_estimado`, control de `nivel_dia_cero` y `orden` en requisitos, y validación del UUID opcional de `revisor_asignado_id`.
- **Normalización de RUT en invitaciones:**
  - Al invitar por RUT (`InviteProveedor`), se eliminan puntos, guiones y espacios y se convierte el texto a mayúsculas, **sin validar formato ni dígito verificador**. Si tras normalizar coinciden múltiples registros en `empresas`, se selecciona el primero ordenado por `id`.
- **Reglas de adjudicación e historial de invitaciones:**
  - Al adjudicar una licitación (`PATCH /api/v1/licitaciones/:id/estado` con `estado = "ADJUDICADA"`), se actualiza `licitaciones.empresa_adjudicada_id`, `fecha_adjudicacion` y se marca **únicamente** la invitación del proveedor ganador con `estado = 'ADJUDICADA'` dentro de la misma transacción.
  - **No se muta destructivamente el estado del resto de las invitaciones:** los proveedores no ganadores conservan su estado histórico (`ACEPTADA`, `RECHAZADA`, `INVITADO`, etc.) para preservar trazabilidad ante auditorías, eventuales impugnaciones o desestimiento del adjudicatario.
- **Errores y cobertura de tests:**
  - Se mejoraron los mensajes de error del flujo de invitaciones y de validación de proveedor/invitación, respaldados por tests unitarios puntuales para estos casos y para la normalización de RUT. _(No existe aún una suite E2E automatizada en el repositorio)._

### 4. Higiene de repositorio y entorno local

- Se ajustaron los saltos de línea a `LF` en `infra/postgres/01-roles.sh` y se agregó la regla correspondiente en `.gitattributes` para evitar errores de ejecución en contenedores Linux desde entornos Windows.

### 5. Inventario completo de endpoints v1

#### Módulo `identidad`

| Método | Endpoint                | Handler       | Descripción                                                 |
| :----- | :---------------------- | :------------ | :---------------------------------------------------------- |
| `GET`  | `/health`               | `Health`      | Verifica estado del servicio.                               |
| `POST` | `/api/v1/auth/register` | `Register`    | Registra usuario, empresa y rol `ADMIN` en una transacción. |
| `POST` | `/api/v1/auth/login`    | `Login`       | Valida credenciales y genera token de sesión.               |
| `GET`  | `/api/v1/usuarios`      | `ListUsers`   | Lista todos los usuarios activos con su empresa y rol.      |
| `GET`  | `/api/v1/usuarios/:id`  | `GetUserByID` | Obtiene el detalle de un usuario activo por UUID.           |

#### Módulo `licitaciones`

| Método  | Endpoint                                | Handler             | Descripción                                                                             |
| :------ | :-------------------------------------- | :------------------ | :-------------------------------------------------------------------------------------- |
| `POST`  | `/api/v1/licitaciones`                  | `Create`            | Crea una licitación en `BORRADOR` con código `LIC-YYYY-XXXXXX`.                         |
| `GET`   | `/api/v1/licitaciones`                  | `List`              | Lista licitaciones (soporta `?empresa_mandante_id=` y `?empresa_proveedora_id=`).       |
| `GET`   | `/api/v1/licitaciones/:id`              | `GetDetalle`        | Retorna cabecera, requisitos e invitaciones de la licitación.                           |
| `GET`   | `/api/v1/licitaciones/:id/invitaciones` | `ListInvitaciones`  | Lista las invitaciones asociadas a la licitación.                                       |
| `PUT`   | `/api/v1/licitaciones/:id`              | `UpdateDraft`       | Actualiza campos de una licitación mientras esté en `BORRADOR`.                         |
| `POST`  | `/api/v1/licitaciones/:id/requisitos`   | `AddRequisito`      | Añade un requisito documental (solo en `BORRADOR`).                                     |
| `POST`  | `/api/v1/licitaciones/:id/invitaciones` | `InviteProveedor`   | Invita a una empresa proveedora activa mediante su RUT normalizado.                     |
| `POST`  | `/api/v1/licitaciones/:id/publicar`     | `Publish`           | Cambia estado de `BORRADOR` a `PUBLICADA` (exige $\ge 1$ requisito y $\ge 1$ invitado). |
| `PATCH` | `/api/v1/licitaciones/:id/estado`       | `ChangeEstado`      | Ejecuta transiciones del ciclo (`EN_EVALUACION`, `ADJUDICADA`, `CERRADA`, `CANCELADA`). |
| `PATCH` | `/api/v1/licitaciones/:id/invitacion`   | `RespondInvitacion` | Permite al proveedor aceptar (`ACEPTADA`) o rechazar (`RECHAZADA`) la invitación.       |

---

## Guía de prueba manual E2E en Postman

> **Nota:** Esta guía documenta el recorrido manual recomendado para verificar el flujo completo sobre una base local recién inicializada (`docker-compose down -v && docker-compose up --build`).

### Paso 1: Registro de actores (Mandante y 3 Proveedores)

**Endpoint:** `POST http://localhost:8080/api/v1/auth/register`

1. **Mandante (`Constructora Andes SpA`):**

```json
{
  "email": "mandante.andes@demo.cl",
  "password": "Password123!",
  "first_name": "Ana",
  "last_name": "Soto",
  "organization_name": "Constructora Andes SpA",
  "organization_rut": "76111222-3"
}
```

2. **Proveedor 1 (`Suministros Sur Ltda.` - Ganador):**

```json
{
  "email": "prov1.sur@demo.cl",
  "password": "Password123!",
  "first_name": "Luis",
  "last_name": "Rojas",
  "organization_name": "Suministros Sur Ltda.",
  "organization_rut": "77222333-4"
}
```

3. **Proveedor 2 (`Servicios Norte SpA` - Acepta, no gana):**

```json
{
  "email": "prov2.norte@demo.cl",
  "password": "Password123!",
  "first_name": "Carla",
  "last_name": "Mora",
  "organization_name": "Servicios Norte SpA",
  "organization_rut": "78333444-5"
}
```

4. **Proveedor 3 (`Ingeniería Pacífico S.A.` - Rechaza invitación):**

```json
{
  "email": "prov3.pacifico@demo.cl",
  "password": "Password123!",
  "first_name": "Diego",
  "last_name": "Paz",
  "organization_name": "Ingeniería Pacífico S.A.",
  "organization_rut": "79444555-6"
}
```

5. **Consultar IDs generados:**
   - `GET http://localhost:8080/api/v1/usuarios`
   - `GET http://localhost:8080/api/v1/usuarios/{{usuario_id}}`

---

### Paso 2: Creación y edición en `BORRADOR`

1. **Crear licitación (`POST http://localhost:8080/api/v1/licitaciones`):**

```json
{
  "empresa_mandante_id": "{{mandante_empresa_id}}",
  "creado_por_id": "{{mandante_usuario_id}}",
  "titulo": "Suministro de Hormigón y Áridos Obra Sur",
  "descripcion": "Provisión mensual de hormigón premezclado y áridos para faena en Santiago.",
  "moneda": "CLP",
  "monto_estimado": 45000000,
  "monto_es_publico": true,
  "fecha_cierre_ofertas": "2027-02-15T23:59:59Z"
}
```

2. **Editar borrador (`PUT http://localhost:8080/api/v1/licitaciones/{{licitacion_id}}`):**

```json
{
  "titulo": "Suministro de Hormigón y Áridos Obra Sur (Rev. 1)",
  "descripcion": "Provisión mensual de hormigón premezclado y áridos para faena en Santiago.",
  "moneda": "CLP",
  "monto_estimado": 45000000,
  "monto_es_publico": true,
  "fecha_cierre_ofertas": "2027-02-15T23:59:59Z"
}
```

---

### Paso 3: Carga de requisitos documentales

**Endpoint:** `POST http://localhost:8080/api/v1/licitaciones/{{licitacion_id}}/requisitos`

1. **Requisito Legal (Nivel 1):**

```json
{
  "categoria": "LEGAL",
  "nivel_dia_cero": 1,
  "nombre": "Certificado de Vigencia y Poderes",
  "descripcion": "Escritura o certificado actualizado menor a 60 días.",
  "es_obligatorio": true,
  "requiere_vigencia": true,
  "orden": 1
}
```

2. **Requisito Financiero (Nivel 2):**

```json
{
  "categoria": "FINANCIERO",
  "nivel_dia_cero": 2,
  "nombre": "Carpeta Tributaria / Balance",
  "descripcion": "Último balance o declaración anual disponible.",
  "es_obligatorio": true,
  "requiere_vigencia": false,
  "orden": 2
}
```

---

### Paso 4: Invitación a múltiples proveedores

**Endpoint:** `POST http://localhost:8080/api/v1/licitaciones/{{licitacion_id}}/invitaciones`

- **Proveedor 1:**

```json
{
  "rut_proveedor": "77222333-4",
  "invitado_por_id": "{{mandante_usuario_id}}"
}
```

- **Proveedor 2:**

```json
{
  "rut_proveedor": "78333444-5",
  "invitado_por_id": "{{mandante_usuario_id}}"
}
```

- **Proveedor 3:**

```json
{
  "rut_proveedor": "79444555-6",
  "invitado_por_id": "{{mandante_usuario_id}}"
}
```

---

### Paso 5: Publicación y consultas de verificación

- **Publicar:** `POST http://localhost:8080/api/v1/licitaciones/{{licitacion_id}}/publicar` _(sin body)_
- **Detalle completo:** `GET http://localhost:8080/api/v1/licitaciones/{{licitacion_id}}`
- **Listado de invitaciones:** `GET http://localhost:8080/api/v1/licitaciones/{{licitacion_id}}/invitaciones`

---

### Paso 6: Respuestas de los proveedores invitados

**Endpoint:** `PATCH http://localhost:8080/api/v1/licitaciones/{{licitacion_id}}/invitacion`

- **Proveedor 1 acepta:**

```json
{
  "empresa_proveedora_id": "{{prov1_empresa_id}}",
  "estado": "ACEPTADA"
}
```

- **Proveedor 2 acepta:**

```json
{
  "empresa_proveedora_id": "{{prov2_empresa_id}}",
  "estado": "ACEPTADA"
}
```

- **Proveedor 3 rechaza:**

```json
{
  "empresa_proveedora_id": "{{prov3_empresa_id}}",
  "estado": "RECHAZADA"
}
```

---

### Paso 7: Evaluación, adjudicación única y cierre

**Endpoint:** `PATCH http://localhost:8080/api/v1/licitaciones/{{licitacion_id}}/estado`

1. **Pasar a evaluación:**

```json
{
  "estado": "EN_EVALUACION"
}
```

2. **Adjudicar exclusivamente al Proveedor 1:**

```json
{
  "estado": "ADJUDICADA",
  "empresa_adjudicada_id": "{{prov1_empresa_id}}"
}
```

3. **Cerrar licitación:**

```json
{
  "estado": "CERRADA"
}
```

4. **Consultas finales por vista de actor:**
   - **Invitaciones (1 `ADJUDICADA`, 1 `ACEPTADA`, 1 `RECHAZADA`):** `GET http://localhost:8080/api/v1/licitaciones/{{licitacion_id}}/invitaciones`
   - **Bandeja Mandante:** `GET http://localhost:8080/api/v1/licitaciones?empresa_mandante_id={{mandante_empresa_id}}`
   - **Bandeja Proveedor Ganador:** `GET http://localhost:8080/api/v1/licitaciones?empresa_proveedora_id={{prov1_empresa_id}}`
   - **Bandeja Proveedor No Ganador:** `GET http://localhost:8080/api/v1/licitaciones?empresa_proveedora_id={{prov2_empresa_id}}`

---

## Consecuencias

- **Positivas:**
  - Se elimina cualquier acoplamiento directo entre la capa de servicio de `identidad` y `pgxpool.Pool`, dejando ambos módulos alineados bajo `handler -> service -> repository`.
  - La base de datos garantiza integridad referencial multi-tenant y evita adjudicaciones inválidas a proveedores externos no invitados.
  - El historial de invitaciones permanece auditable tras la adjudicación sin pérdida de estados previos, y las reglas del servicio cuentan con validaciones más estrictas y tests unitarios dedicados.
- **Riesgos y deudas técnicas:**
  - **Migraciones existentes:** al editar `00002_licitaciones_base.sql` en lugar de crear una migración `00003`, cualquier entorno que ya tenga registrada la versión `2` de Goose no aplicará automáticamente las nuevas constraints sin recrear el volumen o ejecutar una migración correctiva.
  - **Trazabilidad de `actualizado_en` en invitaciones:** falta incorporar trigger o `SET actualizado_en = NOW()` al actualizar el estado de una invitación.
  - **Validación de RUT:** la normalización actual no verifica formato ni dígito verificador y desambigua colisiones tomando el primer registro por ID.
  - **Pendientes para próximos ADRs:** incorporar pruebas E2E automatizadas, middleware de autenticación/RBAC sustituyendo los IDs explícitos en los payloads, y evaluar el enmascaramiento de `empresa_adjudicada_id` en `ListByProveedor`.
