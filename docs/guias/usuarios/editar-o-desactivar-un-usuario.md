# Editar o desactivar un usuario

**Módulo:** Usuarios
**Quién puede hacerlo:** Administrador del tenant
**Pantalla:** Administración → Usuarios

## Para qué sirve

Corregir los datos de una persona, cambiarle el rol o impedir que siga ingresando.

## Antes de empezar

- La persona debe existir en la lista de usuarios.

## Pasos

1. Entra a **Administración** → **Usuarios**.
2. Usa **Buscar** si hace falta y haz clic en el nombre de la persona.
3. Cambia **Nombre**, **Rol** o los campos personalizados.
4. Para impedirle ingresar, cambia **Estado** a **Inactivo**. Para devolverle el acceso, **Activo**.
5. Haz clic en **Guardar**.

## Cómo saber que funcionó

Aparece el mensaje "Los cambios se guardaron." Si desactivaste a la persona o le cambiaste el rol,
sus sesiones abiertas se cierran en ese momento.

## Si algo sale mal

| Mensaje en pantalla | Qué significa | Qué hacer |
|---|---|---|
| No puedes cambiar tu propio rol ni desactivarte. Pídeselo a otro administrador. | Estás editando tu propio usuario | Pide el cambio a otro administrador |
| Debe quedar al menos un administrador activo. | Es el último administrador de la organización | Nombra antes a otro administrador |
| No tienes permiso para hacer esta operación. | Solo un super administrador puede modificar a otro | Pídeselo a un super administrador |
| El nombre debe tener entre 2 y 120 caracteres. | El nombre está vacío o es muy largo | Corrígelo |

## Guías relacionadas

- [Crear un usuario](crear-un-usuario.md)
- [Generar un código de acceso](generar-un-codigo-de-acceso.md)
