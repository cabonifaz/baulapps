# Crear un usuario

**Módulo:** Usuarios
**Quién puede hacerlo:** Administrador del tenant
**Pantalla:** Administración → Usuarios

## Para qué sirve

Dar de alta a una persona de tu organización para que pueda ingresar al Baúl.

## Antes de empezar

- Ten a la mano el correo y el nombre de la persona.
- Si tu organización usa campos personalizados obligatorios, ten esos datos también.

## Pasos

1. Entra a **Administración** → **Usuarios**.
2. Baja hasta la sección **Crear usuario**.
3. Completa **Correo**. Con ese correo ingresará la persona y no se puede cambiar después.
4. Completa **Nombre**.
5. Elige el **Rol**: **Usuario** para quien solo usa el Baúl, **Administrador** para quien además lo administra.
6. Completa los campos personalizados, si aparecen.
7. Haz clic en **Crear usuario**.
8. En la ficha que se abre, haz clic en **Generar código de acceso** y entrega el código a la persona.

## Cómo saber que funcionó

Se abre la ficha de la persona con el mensaje "El usuario se creó. Genera su código de acceso para
que defina su contraseña." En la lista aparece con **Sin contraseña** hasta que la defina.

## Si algo sale mal

| Mensaje en pantalla | Qué significa | Qué hacer |
|---|---|---|
| Ya existe un usuario con ese correo. | Esa persona ya está registrada | Búscala en la lista |
| Escribe un correo válido, por ejemplo nombre@empresa.com. | El correo está mal escrito | Corrígelo |
| El nombre debe tener entre 2 y 120 caracteres. | El nombre está vacío o es muy largo | Corrígelo |
| Completa todos los campos obligatorios. | Falta un campo personalizado obligatorio | Complétalo |
| Revisa los campos personalizados: hay un valor con formato incorrecto. | Un número, fecha u opción no es válido | Corrige ese campo |

## Guías relacionadas

- [Generar un código de acceso](generar-un-codigo-de-acceso.md)
- [Editar o desactivar un usuario](editar-o-desactivar-un-usuario.md)
- [Administrar campos personalizados](../configuracion/administrar-campos-personalizados.md)
