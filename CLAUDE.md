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
go test -count=1 -p 1 ./pruebas/...                      # integración (usa .env.test; vacía baul_test)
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
cmd/baul/            subcomandos servir | migrar | arrancar
internal/config/     variables de entorno
internal/bd/         pool MySQL y migraciones
internal/middleware/ registro, cabeceras, rate limit, resolución de tenant
internal/tenants/    dominio de tenants (llama a SP)
internal/vistas/     render con html/template
internal/servidor/   rutas y ciclo de vida HTTP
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
