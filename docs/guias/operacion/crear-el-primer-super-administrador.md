# Crear el primer super administrador

**Módulo:** Operación
**Quién puede hacerlo:** Super administrador (persona con acceso al servidor o a Railway)
**Pantalla:** Línea de comandos

## Para qué sirve

Crear la primera cuenta de super administrador de un ambiente recién instalado, o recuperar el
acceso si el super administrador perdió su contraseña y no hay otro que lo ayude.

## Antes de empezar

- Las migraciones del ambiente deben estar aplicadas.
- Necesitas las variables del ambiente (`DB_DSN` y las demás de `.env.example`).

## Pasos

1. Define `BAUL_ADMIN_CORREO` y `BAUL_ADMIN_NOMBRE` con los datos de la persona.
2. Ejecuta `baul crear-superadmin`. En local:
   `BAUL_ARCHIVO_ENV=.env.staging BAUL_ADMIN_CORREO=persona@empresa.com BAUL_ADMIN_NOMBRE="Nombre Apellido" go run ./cmd/baul crear-superadmin`
3. Copia el código de acceso que imprime el comando. **No se vuelve a mostrar.**
4. Abre `/t/plataforma/recuperar`, escribe el correo, el código y la contraseña nueva, y haz clic en **Guardar contraseña**.
5. Ingresa en `/t/plataforma/` y activa la verificación en dos pasos desde **Mi cuenta**.

## Cómo saber que funcionó

El comando muestra "Super administrador listo" con el código de acceso (vale 24 horas, un solo uso).

## Si algo sale mal

| Mensaje en pantalla | Qué significa | Qué hacer |
|---|---|---|
| define BAUL_ADMIN_CORREO y BAUL_ADMIN_NOMBRE | Faltan las variables | Defínelas y repite el comando |
| SUPER_ADMIN_YA_EXISTE | Ya hay un super administrador con otro correo | Pídele que cree la cuenta desde **Administración → Usuarios**, o usa su mismo correo para renovarle el código |
| USUARIO_CORREO_INVALIDO | El correo está mal escrito | Corrígelo |

## Guías relacionadas

- [Aplicar migraciones](aplicar-migraciones.md)
- [Desplegar en Railway](desplegar-en-railway.md)
