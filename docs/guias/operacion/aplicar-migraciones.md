# Aplicar migraciones

**Módulo:** Operación
**Quién puede hacerlo:** Equipo técnico
**Pantalla:** Terminal

## Para qué sirve

Llevar la base de datos de un ambiente a la última versión: tablas y procedimientos almacenados.

## Antes de empezar

- Tienes el archivo `.env.<ambiente>` con `DB_DSN_MIGRACION`, o esa variable definida en tu terminal.
- En Railway no hace falta este paso: el despliegue aplica las migraciones solo.

## Pasos

1. Abre una terminal en la carpeta del proyecto.
2. Ejecuta, cambiando el ambiente si hace falta:

   ```bash
   BAUL_ARCHIVO_ENV=.env.staging go run ./cmd/baul migrar
   ```

   En PowerShell:

   ```powershell
   $env:BAUL_ARCHIVO_ENV = ".env.staging"; go run ./cmd/baul migrar
   ```

## Cómo saber que funcionó

La terminal muestra `migraciones al día` con el número de versión aplicado.

## Si algo sale mal

| Mensaje en pantalla | Qué significa | Qué hacer |
|---|---|---|
| `DSN de base de datos vacío` | No se encontró `DB_DSN_MIGRACION` | Revisa el archivo `.env.<ambiente>` |
| `aplicar migraciones: ...` | Una migración tiene un error | Corrige la migración en una nueva versión y vuelve a ejecutar |
| `la migración N quedó a medias` | Una migración falló a mitad de camino | Revisa la base a mano, deja la tabla `schema_migrations` en la última versión correcta con `dirty = 0` y vuelve a ejecutar |

## Para crear una migración nueva

1. Agrega dos archivos en `db/migrations` con el siguiente número correlativo:
   `000003_<descripcion>.up.sql` y `000003_<descripcion>.down.sql`.
2. Si es un procedimiento almacenado, usa un archivo por procedimiento: `DROP PROCEDURE IF EXISTS`
   seguido de `CREATE PROCEDURE` en el `.up.sql`, y `DROP PROCEDURE IF EXISTS` en el `.down.sql`.
3. Ejecuta las pruebas de integración: `go test -count=1 -p 1 ./pruebas/...`.

## Guías relacionadas

- [Desplegar en Railway](desplegar-en-railway.md)
