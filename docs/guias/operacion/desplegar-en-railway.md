# Desplegar en Railway

**Módulo:** Operación
**Quién puede hacerlo:** Equipo técnico
**Pantalla:** Railway → proyecto de Baúl

## Para qué sirve

Dejar Baúl publicado en Railway, conectado a la base de datos del ambiente elegido.

## Antes de empezar

- La base del ambiente ya existe, con sus dos usuarios (ver "Bases de datos" en el README).
- Tienes a la mano el `DB_DSN` y el `DB_DSN_MIGRACION` de ese ambiente.
- El servidor MySQL acepta conexiones desde Railway.

## Pasos

1. En Railway, haz clic en **New Project** → **Deploy from GitHub repo** y elige `cabonifaz/baulapps`.
2. Abre el servicio creado y entra a la pestaña **Variables**.
3. Agrega estas variables:

   | Variable | Valor |
   |---|---|
   | `BAUL_ENTORNO` | `staging`, `preprod` o `prod` |
   | `DB_DSN` | El DSN del usuario `baul_<amb>_app` |
   | `DB_DSN_MIGRACION` | El DSN del usuario `baul_<amb>_mig` |
   | `BAUL_PROXIES_CONFIABLES` | `1` |
   | `BAUL_DOMINIO_BASE` | Vacío mientras no haya dominio propio |
   | `BAUL_LLAVE_MAESTRA` | Una llave propia de ese ambiente (`openssl rand -base64 32`). Guárdala: no se puede recuperar |
   | `BAUL_URL_PUBLICA` | La dirección https del servicio, sin barra final (por ejemplo `https://baul-staging.up.railway.app`). Si aún no tienes dominio, genera primero el del paso 4 y vuelve a este paso |

4. En la pestaña **Settings**, sección **Networking**, haz clic en **Generate Domain**.
5. En **Settings** → **Deploy**, elige la región más cercana al servidor MySQL.
6. Haz clic en **Deploy**.

Railway construye la imagen con el `Dockerfile`. Al iniciar, el programa aplica los cambios pendientes
de base de datos y luego enciende el servidor.

## Cómo saber que funcionó

- El despliegue aparece como **Active**.
- Al abrir `https://<dominio generado>/salud` se ve `ok`.
- Al abrir `https://<dominio generado>/t/plataforma/` se ve la pantalla "Baúl de Plataforma Baúl".

## Si algo sale mal

| Mensaje en los registros | Qué significa | Qué hacer |
|---|---|---|
| `DSN de base de datos vacío` | Falta `DB_DSN` o `DB_DSN_MIGRACION` | Agrega la variable y vuelve a desplegar |
| `BAUL_URL_PUBLICA es obligatoria` | Falta la dirección pública | Agrega `BAUL_URL_PUBLICA` con la dirección https del servicio |
| `BAUL_LLAVE_MAESTRA: ...` | Falta la llave maestra o no es un base64 de 32 bytes | Genera una con `openssl rand -base64 32` y agrégala |
| `conectar a MySQL` | El servidor MySQL no responde o rechaza la clave | Revisa host, puerto, usuario y clave |
| `aplicar migraciones` | Un cambio de base de datos falló | Sigue la guía [Aplicar migraciones](aplicar-migraciones.md) |

## Guías relacionadas

- [Aplicar migraciones](aplicar-migraciones.md)
