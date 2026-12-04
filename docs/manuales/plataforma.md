# Manual de plataforma

## Qué es

Es el espacio del super administrador. Desde aquí se crean las organizaciones (tenants) que usan Baúl
y se suspenden o reactivan cuando hace falta.

## Quién lo usa

| Rol | Qué puede hacer |
|---|---|
| Super administrador | Crear tenants, buscarlos, suspenderlos y reactivarlos, y crear el primer administrador de cada uno |

El super administrador es un usuario del tenant reservado **Plataforma Baúl** (código `plataforma`).
Nadie más ve el menú **Plataforma**.

## Pantallas

### Tenants

- **Cómo llegar:** Plataforma → Tenants
- **Qué muestra:** la lista de todas las organizaciones con su nombre, código, RUC, estado y fecha de creación.
- **Botones:**
  - **Buscar** — filtra la lista por nombre o código.
  - **Suspender** — bloquea el acceso a ese tenant.
  - **Reactivar** — devuelve el acceso a un tenant suspendido.
  - **Crear tenant** — da de alta una organización nueva con los datos del formulario.
  - **Crear administrador** — abre el formulario para dar de alta al administrador de ese tenant.
  - **Anterior** / **Siguiente** — cambian de página cuando hay más de 25 tenants.

### Crear administrador

- **Cómo llegar:** Plataforma → Tenants → **Crear administrador** en la fila del tenant
- **Qué muestra:** los campos **Correo** y **Nombre** del nuevo administrador.
- **Botones:** **Crear administrador** — crea a la persona y muestra, una única vez, su código de acceso.

## Reglas

- El **código** forma parte de la dirección del tenant (`/t/codigo/` o `codigo.dominio`). Solo admite
  minúsculas, números y guiones, y **no se puede cambiar** después de crearlo.
- No puede haber dos tenants con el mismo código ni con el mismo RUC.
- Algunos códigos están reservados y no se pueden usar: `www`, `api`, `admin`, `app`, `mail`,
  `static`, `estaticos`, `salud` y `t`.
- El RUC es opcional; si se escribe, debe tener 11 dígitos.
- El tenant **Plataforma Baúl** no se puede suspender.
- Un tenant suspendido responde "Acceso no permitido" en todas sus direcciones. El cambio puede
  tardar hasta 30 segundos en notarse.
- Cada tenant nuevo nace con la configuración por defecto: colores de Baúl, zona horaria
  America/Lima, idioma Español y la política de seguridad estándar.
- Todas las altas, suspensiones y reactivaciones quedan en la **Auditoría** del tenant Plataforma Baúl.

## Guías paso a paso

- [Crear un tenant](../guias/plataforma/crear-un-tenant.md)
- [Suspender o reactivar un tenant](../guias/plataforma/suspender-o-reactivar-un-tenant.md)
- [Crear el administrador de un tenant](../guias/plataforma/crear-el-administrador-de-un-tenant.md)
- El registro de aplicaciones (Plataforma → Aplicaciones) tiene su propio [Manual de aplicaciones](aplicaciones.md).

## Preguntas frecuentes

**Me equivoqué en el código de un tenant. ¿Cómo lo corrijo?**
El código no se puede cambiar. Suspende el tenant mal creado y crea uno nuevo con el código correcto.

**No veo el menú Plataforma.**
Solo aparece para los super administradores, y solo dentro del tenant Plataforma Baúl.
