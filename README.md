# Baúl

Intranet multitenant con SSO propio. El usuario inicia sesión una sola vez y accede, como en un baúl de
aplicaciones, a herramientas que viven en otros repositorios. Solo entra a las apps donde su usuario
existe, con el rol configurado dentro de cada app.

Monolito en Go + `html/template` + htmx, con MySQL 8 y toda la lógica de negocio en stored procedures.
Las reglas del proyecto están en [CLAUDE.md](CLAUDE.md).

## Estado

| Fase | Contenido | Estado |
|---|---|---|
| 1 | Base: estructura, configuración, MySQL, migraciones, middleware, CI, Docker | Hecha |
| 2 | Tenants y configuración (identidad, marca, preferencias, seguridad, campos, auditoría) | Hecha |
| 3 | Usuarios y login (alta de usuarios, contraseña, MFA TOTP, bloqueo, recuperación, sesiones en MySQL) | Hecha |
| 4 | Proveedor SSO (OIDC) | Pendiente (ya existen las llaves de firma, `/.well-known/jwks.json` y los tokens de servicio) |
| 5 | Registro de apps (alta, secretos, prueba de conexión, habilitación por tenant) | Hecha |
| 6 | El Baúl (apps del tenant con el acceso y el rol de cada persona) | Hecha |
| 7 | Centro de ayuda | Pendiente |

## Requisitos

- Go 1.27 o superior.
- Acceso a un MySQL 8 con una base por ambiente y dos usuarios por base (ver más abajo).

## Desarrollo local

1. Copia `.env.example` como `.env.staging` y completa `DB_DSN`, `DB_DSN_MIGRACION` y `BAUL_LLAVE_MAESTRA`
   (`openssl rand -base64 32`).
2. Aplica las migraciones:

   ```bash
   BAUL_ARCHIVO_ENV=.env.staging go run ./cmd/baul migrar
   ```

3. Inicia el servidor:

   ```bash
   BAUL_ARCHIVO_ENV=.env.staging go run ./cmd/baul servir
   ```

4. La primera vez, crea el super administrador y define su contraseña con el código que imprime
   (ver [la guía](docs/guias/operacion/crear-el-primer-super-administrador.md)):

   ```bash
   BAUL_ARCHIVO_ENV=.env.staging BAUL_ADMIN_CORREO=tu@correo.com BAUL_ADMIN_NOMBRE="Tu Nombre" go run ./cmd/baul crear-superadmin
   ```

5. Abre <http://localhost:8080/t/plataforma/> e ingresa.

En PowerShell: `$env:BAUL_ARCHIVO_ENV = ".env.staging"; go run ./cmd/baul servir`.

## Cómo se resuelve el tenant

- Por subdominio: `https://{codigo}.{BAUL_DOMINIO_BASE}/`.
- Por ruta: `https://host/t/{codigo}/` (siempre disponible; es lo que se usa mientras no haya dominio).

El tenant nunca se toma de formularios, query ni cabeceras enviadas por el usuario.

## Bases de datos

| Ambiente | Base | Usuario de migración (DDL) | Usuario de la app (solo EXECUTE) |
|---|---|---|---|
| Staging | `baul_staging` | `baul_staging_mig` | `baul_staging_app` |
| Pre producción | `baul_preprod` | `baul_preprod_mig` | `baul_preprod_app` |
| Producción | `baul_prod` | `baul_prod_mig` | `baul_prod_app` |
| Pruebas | `baul_test` | `baul_test_mig` | `baul_test_app` |

Para preparar un ambiente nuevo en otro servidor:

```sql
CREATE DATABASE baul_<amb> CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci;
CREATE USER 'baul_<amb>_mig'@'%' IDENTIFIED BY '<clave larga aleatoria>';
CREATE USER 'baul_<amb>_app'@'%' IDENTIFIED BY '<otra clave larga aleatoria>';
GRANT ALL PRIVILEGES ON baul_<amb>.* TO 'baul_<amb>_mig'@'%';
GRANT EXECUTE ON baul_<amb>.* TO 'baul_<amb>_app'@'%';
```

## Pruebas y auditoría

```bash
go test ./internal/...                 # unitarias
go test -count=1 -p 1 ./pruebas/...         # integración completa contra baul_test (lee .env.test)
go test -short -count=1 -p 1 ./pruebas/...  # integración rápida: reutiliza el esquema ya migrado
golangci-lint run
gosec ./...
govulncheck ./...
```

Las pruebas de integración **vacían por completo** la base a la que apuntan; por seguridad se niegan a
correr si el nombre de la base no termina en `_test`. No ejecutes dos corridas a la vez sobre la misma base.

## CI (GitHub Actions)

`.github/workflows/ci.yml` ejecuta en cada PR y en las ramas `staging`, `preprod` y `prod`: golangci-lint, gosec, govulncheck, Semgrep
(OWASP Top 10), Gitleaks, tests con cobertura, build de la imagen con Trivy y un chequeo que falla el PR
si cambia código sin cambios en `/docs`. Cualquier hallazgo alto o crítico bloquea el merge.

El repositorio no guarda secretos: el job de pruebas levanta un MySQL efímero dentro de la propia corrida.
Las credenciales reales de cada ambiente viven solo en los `.env.<amb>` locales y en las variables de Railway.

Para que el merge quede realmente bloqueado, marca los cinco jobs como obligatorios en
**Settings → Branches → Branch protection rules** de las tres ramas.

## Ramas

| Rama | Ambiente | Base de datos |
|---|---|---|
| `staging` | Staging | `baul_staging` |
| `preprod` | Pre producción | `baul_preprod` |
| `prod` | Producción | `baul_prod` |

El trabajo entra por `staging`, se promueve a `preprod` y de ahí a `prod`, siempre por pull request.
En Railway, cada ambiente despliega desde su rama.

## Despliegue en Railway

La guía paso a paso está en [docs/guias/operacion/desplegar-en-railway.md](docs/guias/operacion/desplegar-en-railway.md).
Resumen:

1. **Servicio del monolito**: crea un servicio desde este repositorio. Railway detecta `railway.toml`,
   construye el `Dockerfile` y usa `/salud` como healthcheck.
2. **Variables** del servicio (ver `.env.example`): `BAUL_ENTORNO`, `DB_DSN`, `DB_DSN_MIGRACION`,
   `BAUL_PROXIES_CONFIABLES=1`, y `BAUL_DOMINIO_BASE` cuando exista el dominio.
3. **Arranque**: la imagen es distroless (sin shell), así que el "script de arranque" es el propio
   binario: `baul arrancar` aplica las migraciones pendientes y luego inicia el servidor. Si una
   migración falla, el despliegue falla y la versión anterior sigue atendiendo.
4. **Región**: elige la región de Railway más cercana al servidor MySQL; cada llamada a un SP paga la
   latencia entre ambos.

### MySQL

Este proyecto usa el servidor MySQL propio de la organización, con una base por ambiente.

Si se prefiere un MySQL dentro de Railway, crea un servicio con la imagen `mysql:8` y este start command,
ajustado para poca RAM:

```
docker-entrypoint.sh mysqld --innodb-use-native-aio=0 --disable-log-bin --performance_schema=0 --innodb_buffer_pool_size=128M --max_connections=50
```

Luego crea la base y los dos usuarios con el SQL de la sección anterior y apunta `DB_DSN` y
`DB_DSN_MIGRACION` al host privado del servicio (`mysql.railway.internal:3306`).

## Consumo de memoria

- `GOMEMLIMIT=64MiB` en la imagen.
- Pool MySQL de 10 conexiones como máximo.
- Caché de tenants y rate limit en memoria, ambos con tope de entradas.
- Plantillas, estáticos y migraciones incrustados en el binario.
