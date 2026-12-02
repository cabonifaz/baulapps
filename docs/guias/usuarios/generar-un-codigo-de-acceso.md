# Generar un código de acceso

**Módulo:** Usuarios
**Quién puede hacerlo:** Administrador del tenant
**Pantalla:** Administración → Usuarios

## Para qué sirve

Darle a una persona un código de un solo uso para que defina su contraseña: cuando es nueva, cuando
la olvidó o cuando su cuenta quedó bloqueada por intentos fallidos.

## Antes de empezar

- La persona debe estar **Activa**.
- Ten una forma segura de entregarle el código: en persona o por llamada.

## Pasos

1. Entra a **Administración** → **Usuarios**.
2. Haz clic en el nombre de la persona.
3. En la sección **Acceso**, haz clic en **Generar código de acceso**.
4. Copia el código que aparece. **No se volverá a mostrar.**
5. Entrégaselo a la persona y pídele que siga la guía [Definir o recuperar la contraseña](../acceso/definir-o-recuperar-la-contrasena.md).

## Cómo saber que funcionó

Se abre la pantalla **Código de acceso** con un código con la forma `XXXX-XXXX-XXXX-XXXX`.
Vale 24 horas y sirve una sola vez.

## Si algo sale mal

| Mensaje en pantalla | Qué significa | Qué hacer |
|---|---|---|
| El usuario no existe o está inactivo. | La persona está desactivada | Cámbiale el **Estado** a **Activo** y vuelve a intentarlo |
| No tienes permiso para hacer esta operación. | El código de un super administrador solo lo genera otro super administrador | Pídeselo a un super administrador |

Si perdiste el código antes de entregarlo, genera otro: el anterior deja de servir.

## Guías relacionadas

- [Crear un usuario](crear-un-usuario.md)
- [Definir o recuperar la contraseña](../acceso/definir-o-recuperar-la-contrasena.md)
