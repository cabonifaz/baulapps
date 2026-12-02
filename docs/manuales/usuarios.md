# Manual de usuarios

## Qué es

Es donde cada organización administra a sus personas: las da de alta, les asigna un rol, las
desactiva cuando ya no deben entrar y les entrega el código con el que definen su contraseña.

## Quién lo usa

| Rol | Qué puede hacer |
|---|---|
| Administrador del tenant | Crear y editar usuarios de su organización, generar códigos de acceso y restablecer la verificación en dos pasos |
| Super administrador | Lo mismo, dentro del tenant **Plataforma Baúl**; además puede nombrar a otros super administradores |
| Usuario | No ve esta pantalla |

## Pantallas

### Usuarios

- **Cómo llegar:** Administración → Usuarios
- **Qué muestra:** la lista de personas con su nombre, correo, rol, estado y cómo ingresan
  (**Sin contraseña**, **Contraseña**, **Contraseña y MFA** o **Bloqueado temporalmente**).
- **Botones:**
  - **Buscar** — filtra por nombre o correo.
  - **Crear usuario** — da de alta a la persona con los datos del formulario.
  - **Anterior** / **Siguiente** — cambian de página cuando hay más de 25 usuarios.
- Al hacer clic en el nombre de una persona se abre su ficha.

### Ficha del usuario

- **Cómo llegar:** Administración → Usuarios → clic en el nombre
- **Qué muestra:** los datos de la persona, sus campos personalizados y la sección **Acceso**.
- **Botones:**
  - **Guardar** — guarda nombre, rol, estado y campos personalizados.
  - **Generar código de acceso** — crea un código de un solo uso para que la persona defina su contraseña.
  - **Restablecer verificación en dos pasos** — solo aparece si la persona la tiene activa; se la quita.

### Código de acceso

- **Cómo llegar:** aparece después de **Generar código de acceso**.
- **Qué muestra:** el código, una única vez, y las instrucciones para entregarlo.
- **Botones:** **Volver** — regresa a la ficha del usuario.

## Reglas

- El **correo** identifica a la persona al ingresar y no se puede cambiar. No puede repetirse dentro
  de la misma organización.
- Los usuarios se crean **sin contraseña**. Cada persona define la suya con un código de acceso;
  ni el administrador ni el sistema conocen la contraseña.
- Un código de acceso vale **24 horas**, sirve **una sola vez** y se anula tras 5 intentos fallidos.
  Generar uno nuevo reemplaza al anterior.
- Canjear un código de acceso también **desbloquea** una cuenta bloqueada por intentos fallidos.
- Nadie puede cambiar su propio rol ni desactivarse a sí mismo.
- Siempre debe quedar al menos un administrador activo en la organización.
- Al desactivar a una persona, cambiarle el rol o restablecer su verificación en dos pasos, se
  cierran sus sesiones al instante.
- Los campos personalizados que se piden son los definidos en **Configuración → Campos personalizados**.
- Solo un super administrador puede modificar a otro super administrador o generarle un código.
- Cada organización ve únicamente a sus propios usuarios.

## Guías paso a paso

- [Crear un usuario](../guias/usuarios/crear-un-usuario.md)
- [Editar o desactivar un usuario](../guias/usuarios/editar-o-desactivar-un-usuario.md)
- [Generar un código de acceso](../guias/usuarios/generar-un-codigo-de-acceso.md)
- [Restablecer la verificación en dos pasos de un usuario](../guias/usuarios/restablecer-la-verificacion-en-dos-pasos.md)

## Preguntas frecuentes

**¿Por qué no hay envío de correo con la contraseña?**
Por ahora Baúl no envía correos. El administrador entrega el código de acceso en persona o por llamada.

**Una persona olvidó su contraseña, ¿qué hago?**
Genera un código de acceso nuevo desde su ficha y entrégaselo.

**¿Puedo borrar un usuario?**
No. Cámbiale el **Estado** a **Inactivo**: deja de poder ingresar y se conserva su historial.
