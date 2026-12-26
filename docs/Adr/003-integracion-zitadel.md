# ADR-003: Integración de ZITADEL para identidad y acceso

Estado: propuesta (2026-12-25). Issue: #4

## Contexto

TenderSecure necesita inicio de sesión, recuperación de contraseña, invitaciones y roles (RF-01 a RF-04 del PRD). La seguridad es un requisito obligatorio, pero la identidad no es el centro de nuestro modelo de negocio. Construirla y mantenerla nosotros le quita tiempo a un equipo de 3 a 5 personas, y un error ahí expone datos de empresas que compiten entre sí.

El producto es B2B: cada empresa administra a sus propios usuarios. ZITADEL cubre ese caso con organizaciones ([escenario B2B](https://zitadel.com/docs/guides/solution-scenarios/b2b)), usa protocolos estándar (OIDC y SAML) y se puede alojar en nuestro propio servidor.

## Decisión

Usar ZITADEL autoalojado como proveedor de identidad, con Docker Compose en desarrollo y en producción.

- **Alcance de este cambio:** solo los contenedores. El backend y el frontend todavía no usan ZITADEL.
- **Contenedores:** `zitadel` (API, OIDC y consola), `zitadel-login` (pantallas de inicio de sesión) y `zitadel-postgres`. Las dos imágenes de ZITADEL quedan fijas en la misma versión, v4.23.2.
- **Base de datos propia:** ZITADEL no comparte el PostgreSQL de la aplicación. Así ninguno accede a los datos del otro y cada uno se respalda y actualiza por separado.
- **Un solo origen, con Caddy:** el login y la API deben responder en la misma URL. En producción se usa el Caddy que ya existía, con un subdominio propio y HTTPS. En desarrollo se agrega uno pequeño en `http://localhost:8085`.
- **Opcional en desarrollo:** se levanta con `make zitadel`; `make up` no lo incluye mientras la aplicación no lo use.
- **Registro público activado:** desde nuestra landing page, una persona podrá registrar su empresa. ZITADEL crea una organización para ella y deja a esa persona como su primer usuario. Los demás usuarios de la empresa pueden entrar por invitación (RF-03).

## Consecuencias

+ No guardamos contraseñas ni programamos su recuperación, las sesiones de login o el segundo factor.
+ Cada empresa cliente puede ser una organización de ZITADEL, con sus propios usuarios y roles.
+ Una empresa puede empezar a usar el sistema sin que tengamos que crearla a mano.
+ Al usar OIDC, cambiar de proveedor más adelante no obliga a rehacer toda la aplicación.
- Producción suma tres contenedores (unos 300 MB de memoria en reposo, medidos en local) y una segunda base de datos que respaldar.
- Cualquiera puede registrarse: hay que protegerse de cuentas falsas o automatizadas y verificar el correo antes de dar acceso.
- Si ZITADEL se cae, nadie puede iniciar sesión.
- La clave maestra (`ZITADEL_MASTERKEY`) no se puede perder: sin ella no se descifran los datos de ZITADEL, ni siquiera desde un respaldo.
- El dominio de ZITADEL se fija en el primer arranque; cambiarlo después exige reconfigurarlo.
- Hay que seguir las actualizaciones de seguridad de ZITADEL y subir la versión de sus dos imágenes a la vez.
- ZITADEL usa la licencia AGPL-3.0. Lo usamos sin modificar, pero conviene revisar la licencia antes de vender el producto.

## Por decidir antes de conectar la aplicación

- **Sesiones:** `Architecture.md` (su ADR-006) propone sesiones en nuestra base de datos con cookie. Se puede mantener, usando ZITADEL solo para verificar la identidad, pero hay que definir cómo se cierra la sesión en ambos lados.
- **Empresas:** registrar una empresa en ZITADEL todavía no crea su tenant en nuestra base de datos. Hay que definir quién lo crea y cómo se relaciona la organización con el `tenant_id` que usa RLS.
- **Formulario de registro:** la landing puede enlazar al que trae ZITADEL (`/ui/login/register/org`) o usar uno propio que cree la organización mediante la API. El de ZITADEL pertenece a su login anterior, no al nuevo.
- **Registro de personas sin empresa:** ZITADEL también permite crear una cuenta suelta (`/ui/v2/login/register`), que queda en la organización por defecto. Hay que decidir si se mantiene.
- **Roles:** si Administrador y Solo lectura se definen en ZITADEL o en nuestra base de datos.
- **Reautenticación:** RF-08 pide volver a ingresar la contraseña para ver datos sensibles; hay que resolverlo con ZITADEL.
- **Correo:** falta un proveedor SMTP. Sin él no se verifican los correos de quienes se registran, ni se envían invitaciones o recuperaciones de contraseña.
