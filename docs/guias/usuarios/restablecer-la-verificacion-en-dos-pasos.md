# Restablecer la verificación en dos pasos de un usuario

**Módulo:** Usuarios
**Quién puede hacerlo:** Administrador del tenant
**Pantalla:** Administración → Usuarios

## Para qué sirve

Quitar la verificación en dos pasos de una persona que perdió o cambió su teléfono, para que pueda
configurarla de nuevo.

## Antes de empezar

- Confirma que quien lo pide es realmente la persona (por ejemplo, en persona o por una llamada).

## Pasos

1. Entra a **Administración** → **Usuarios**.
2. Haz clic en el nombre de la persona.
3. En la sección **Acceso**, haz clic en **Restablecer verificación en dos pasos**.

## Cómo saber que funcionó

Aparece el mensaje "Se quitó la verificación en dos pasos del usuario y se cerraron sus sesiones."
La persona ingresa solo con su contraseña y, si la organización lo exige, deberá configurarla otra vez.

## Si algo sale mal

| Mensaje en pantalla | Qué significa | Qué hacer |
|---|---|---|
| (No aparece el botón) | La persona no tiene la verificación en dos pasos activa | No hace falta restablecerla |
| No tienes permiso para hacer esta operación. | Solo un super administrador puede restablecer la de otro | Pídeselo a un super administrador |

## Guías relacionadas

- [Activar la verificación en dos pasos](../acceso/activar-la-verificacion-en-dos-pasos.md)
- [Definir la política de seguridad](../configuracion/definir-la-politica-de-seguridad.md)
