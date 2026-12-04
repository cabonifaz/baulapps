# Baúl — reglas del proyecto

Baúl es una intranet multitenant con SSO propio (OIDC). El usuario inicia sesión una vez y entra a las
apps registradas donde su usuario existe, con el rol que cada app le asigna.

## Stack (no negociable)

- Monolito en Go, `net/http` estándar. Pantallas con `html/template` + htmx. Sin SPA.
- MySQL 8. **Toda la lógica de negocio vive en stored procedures**; Go solo orquesta
  (sesión, permisos, llamada al SP, render).
- SSO con `github.com/zitadel/oidc` (paquete `op`). Prohibido implementar tokens, firmas o PKCE a mano.
- Contraseñas con argon2id en Go (`golang.org/x/crypto/argon2`); los SP solo guardan el hash.
- MFA TOTP con `github.com/pquerna/otp`.
- Migraciones con golang-migrate en `/db/migrations`.
- Docker multi-stage, imagen final distroless, `GOMEMLIMIT=64MiB`, pool MySQL máximo 10 conexiones.
- Sin Redis, sin Caddy, sin servicios extra. Todo debe correr con ~1 GB de RAM.

## Forma de trabajo

- Se trabaja por fases. Al terminar cada una: lint, tests y auditoría de seguridad, resumen y
  confirmación del responsable antes de seguir.
- Responder y documentar siempre en español.
- Tres ramas, una por ambiente: `staging` → `preprod` → `prod`. El trabajo entra por `staging` y se
  promueve por pull request. No existe `main`.
- El repositorio no guarda secretos, tampoco en GitHub Actions: el CI usa un MySQL efímero.

## Comandos

```bash
BAUL_ARCHIVO_ENV=.env.staging go run ./cmd/baul migrar   # aplica migraciones
BAUL_ARCHIVO_ENV=.env.staging go run ./cmd/baul servir   # inicia el servidor
go test ./internal/...                                   # tests unitarios
go test -count=1 -p 1 ./pruebas/...                      # integración completa (usa .env.test; vacía baul_test)
go test -short -count=1 -p 1 ./pruebas/...               # integración rápida: no vacía ni baja migraciones
golangci-lint run && gosec ./... && govulncheck ./...    # auditoría local
```

## Bases de datos

Servidor MySQL propio (no el de Railway). Una base por ambiente: `baul_staging`, `baul_preprod`,
`baul_prod`, más `baul_test` para pruebas de integración (se vacía en cada corrida).
Cada base tiene dos usuarios: `baul_<amb>_mig` (DDL, solo migraciones) y `baul_<amb>_app` (solo EXECUTE).
Las credenciales viven en `.env.<amb>` (no versionados) y en las variables de Railway.

## Reglas permanentes

### Seguridad

- OWASP ASVS nivel 2 y OWASP Top 10. Ante la duda, la opción más segura.
- Autorización en el backend en cada endpoint. Nunca confiar en el frontend.
- Validar toda entrada; errores genéricos al usuario y detalle solo en logs, sin datos sensibles.
- Nunca tokens en URL, logs ni localStorage. Secretos solo en variables de entorno; `.env.example` al día.
- Cabeceras: CSP estricta (sin estilos ni scripts inline), HSTS, X-Frame-Options DENY, nosniff,
  Referrer-Policy.
- Registrar eventos de seguridad: login, fallos, MFA, 403, cambios de rol, acciones sobre apps y llaves.

### Base de datos

- Toda lógica en SP versionados en `/db/migrations`; nunca crear o alterar SP directo en la BD.
- Un SP por migración: `DROP PROCEDURE IF EXISTS` + `CREATE PROCEDURE` en el `.up.sql` y
  `DROP PROCEDURE IF EXISTS` en el `.down.sql`. Para cambiar un SP se crea una migración nueva.
- No declarar `DEFINER`: el SP queda a nombre del usuario de migración del ambiente.
- Prohibido SQL dinámico (`CONCAT` + `PREPARE`) en los SP; solo parámetros.
- Errores de negocio con `SIGNAL SQLSTATE '45000'` y código propio en `MESSAGE_TEXT`
  (p. ej. `TENANT_CODIGO_DUPLICADO`); transacciones con `HANDLER` + `ROLLBACK`.
- El usuario de BD de la app solo tiene `EXECUTE` sobre los SP.
- Parámetros `OUT`: `CALL` + `SELECT @var` en la misma `sql.Conn`.
- Paginar en los SP; nunca cargar resultados grandes en memoria.
- Fechas en UTC (`UTC_TIMESTAMP(6)`); la sesión MySQL se fija en `+00:00`.

### Multitenant

- Toda tabla tiene `tenant_id`; todo SP recibe `p_tenant_id` como primer parámetro y filtra por él.
- Excepciones únicas y documentadas:
  - Tablas de plataforma, globales por naturaleza: `tenants`, `apps`, `app_redirect_uris`,
    `app_secretos`, `llaves_firma`.
  - `sp_tenant_resolver`, porque es el SP que averigua el tenant a partir del código público.
- El super administrador es un usuario del tenant reservado `plataforma` (`id = 1`).
- El tenant se resuelve en middleware (subdominio o `/t/{codigo}`), nunca desde datos que envía el usuario.
- Cada funcionalidad incluye tests de aislamiento entre tenants.

### Clean code y pruebas

- Funciones pequeñas, nombres claros en español para dominio, sin código muerto.
- Tests unitarios y de integración (contra MySQL real, base `baul_test`) para cada SP y cada regla de acceso.
- No agregar dependencias ni servicios nuevos sin justificar seguridad y consumo de RAM.

### Documentación (Definition of Done)

- Ninguna funcionalidad nueva o modificada está terminada sin su guía paso a paso en
  `/docs/guias/<modulo>/<tarea>.md` y su manual en `/docs/manuales/<modulo>.md`, usando las plantillas
  de `/docs/plantillas`, en lenguaje simple, con nombres de menús y botones idénticos a la interfaz.
- Al terminar cada tarea, listar los documentos creados o actualizados.

## Estructura

```
cmd/baul/            subcomandos servir | migrar | arrancar | crear-superadmin
internal/config/     variables de entorno
internal/bd/         pool MySQL y migraciones
internal/middleware/ registro, cabeceras, rate limit, resolución de tenant
internal/tenants/    tenants: resolución, alta, identidad, preferencias, seguridad, campos
internal/marca/      colores y contraste WCAG, imágenes, tema CSS, caché de marca
internal/auditoria/  actor de cada cambio y consulta de la bitácora
internal/acceso/     contraseñas argon2id, códigos de acceso, sesiones, TOTP y eventos de seguridad
internal/usuarios/   alta, edición y consulta de usuarios por tenant
internal/apps/       registro de apps, secretos, habilitación por tenant y consulta de acceso a cada app
internal/llaves/     llave de firma (cifrada en la base) y tokens de servicio firmados con go-jose
internal/cifrado/    AES-256-GCM con la llave maestra (secretos guardados en la base)
internal/vistas/     render con html/template
internal/servidor/   rutas, handlers de todas las pantallas y ciclo de vida HTTP
db/migrations/       tablas y SP versionados (incrustados en el binario)
web/                 plantillas y estáticos (incrustados en el binario)
docs/                guías y manuales
pruebas/integracion/ tests contra MySQL
```

## Convenciones de código

- Los handlers obtienen el tenant con `middleware.AlcanceDe(ctx)`; los enlaces internos se arman
  con `{{.Prefijo}}/ruta` para funcionar igual con subdominio y con `/t/{codigo}`.
- Las páginas de error se dibujan con `vistas.Renderizador.Error`: nunca exponen detalle técnico,
  solo el código de referencia (`X-Request-Id`) para buscar en los logs.
- Los logs son JSON (`log/slog`) y registran solo la ruta, nunca la query, cabeceras ni cuerpos.
- htmx se sirve desde `/estaticos/js` (versión fijada en el repo), con `allowEval` desactivado.
- Los handlers viven en `internal/servidor` (un archivo por área); los paquetes de dominio
  (`tenants`, `marca`, `auditoria`) solo tienen tipos, validaciones puras y llamadas a SP.
- Toda ruta protegida se registra en `rutasTenant` con su guardia (`admin` o `super`) y se agrega a
  `rutasProtegidas` en `pruebas/integracion/acceso_test.go`.
- El `tenant_id` que se pasa a un SP sale siempre de `tenantID(r)` (middleware), nunca del formulario.
- Todo SP que modifica datos recibe, después de `p_tenant_id`, los parámetros de actor
  `p_actor_id, p_ip, p_solicitud` (`auditoria.Actor.Args()`) y registra el cambio con
  `sp_auditoria_registrar` dentro de su transacción.
- Los SP se llaman con los ayudantes de `internal/bd` (`Ejecutar`, `EjecutarConID`, `UnaFila`, `Filas`),
  que convierten los `SIGNAL 45000` en `*bd.ErrorNegocio`. Cada código nuevo necesita su texto en
  `mensajesNegocio` (`internal/servidor/comun.go`); un test lo verifica.
- Formularios: POST → redirección 303 con `?aviso=<clave>` si salió bien; 422 con el formulario y el
  mensaje si fue un rechazo de negocio. Los textos de aviso salen de una lista fija, nunca de la URL.
- CSRF: `http.CrossOriginProtection` global. No se usan tokens en formularios.
- Marca: se edita en borrador y se publica; `/tema.css` solo emite variables de color re-validadas.
  Las imágenes se validan por bytes mágicos y se re-codifican a PNG (`marca.ProcesarImagen`).
- El servidor MySQL corta conexiones inactivas a los 60 s (`wait_timeout`); el pool las descarta a los 45 s.
- La identidad del usuario llega por `middleware.ConIdentidad`, que solo debe llamar el middleware de
  sesión (`servidor.autenticarSesion`; `ConAutenticador` existe solo para pruebas).
- Sesiones: cookie `baul_sesion` (HttpOnly, SameSite=Lax, Secure fuera de local/test, `Path` = prefijo del
  tenant). En MySQL solo se guarda el sha256 del identificador, que se regenera al ingresar y al
  completar el MFA. Toda consulta de sesión lleva el `tenant_id` del middleware.
- Una sesión puede estar incompleta (falta el código MFA o falta configurarlo): entonces no hay
  identidad en el contexto. Las rutas por rol usan `s.exigir(...)`; las de MFA, `s.conSesion(...)`.
  Sin identidad, un GET redirige a `/ingresar` (o al paso pendiente) y lo demás responde 401.
- Los mensajes de login son genéricos y la verificación gasta el mismo tiempo exista o no el correo
  (`acceso.VerificarSenuelo`). El bloqueo por intentos lo decide `sp_login_registrar_fallo`.
- No hay correo saliente: activar una cuenta o recuperar la contraseña se hace con un código de acceso
  de un solo uso que genera un administrador (se muestra una vez; en la base queda su sha256).
  Nunca viaja un token en la URL.
- Secretos TOTP: cifrados con `cifrado.Caja` usando el contexto `mfa:{tenant}:{usuario}`. Cada código
  sirve una vez (`usuario_mfa.ultimo_paso`).
- Eventos de seguridad: los registran los SP en `eventos_seguridad` (por tenant); los 403 y los
  rechazos CSRF quedan en el log JSON con el campo `evento`.
- Solo un super administrador activo puede crear, modificar o generar códigos para otro super
  administrador; lo validan los SP, no solo el handler.
- `rutasProtegidas` y `rutasDeSesion` en `pruebas/integracion/acceso_test.go` deben listar toda ruta nueva.
- Apps: `apps`, `app_redirect_uris`, `app_secretos` y `llaves_firma` son tablas globales; sus SP exigen
  `p_tenant_id = 1`. `tenant_apps` es por tenant. Una app aparece en un baúl solo si está activa,
  habilitada para el tenant y visible; activarla exige una prueba de conexión exitosa.
- Secretos de app: 256 bits aleatorios con prefijo `baul_`; se muestran una vez y en la base queda su
  sha256. Rotar deja los anteriores con periodo de gracia; revocar es inmediato.
- Tokens: los firma `internal/llaves` con go-jose (RS256, llave privada cifrada con `cifrado.Caja` y
  contexto `llave-firma:{kid}`). El emisor es `BAUL_URL_PUBLICA`; las llaves públicas salen por
  `/.well-known/jwks.json`. Nunca se arma ni se firma un token a mano.
- Solicitudes salientes: solo `apps.Consultor`, que no sigue redirecciones, limita tiempo y tamaño y
  rechaza IPs internas después de resolver el nombre (SSRF). La red interna solo se admite en local y test.
- El baúl consulta `/api/sso/access` de cada app con un token de servicio de 60 s (audiencia = `client_id`)
  y guarda la respuesta en `apps.CacheDeAccesos` por tenant, usuario y app (3 min; 30 s si la app falló).
  El contrato está en `docs/manuales/integracion-de-aplicaciones.md`.
