# Manual de configuración del tenant

## Qué es

Es donde el administrador de una organización define cómo se ve y cómo se comporta su Baúl: sus datos,
su marca, sus preferencias, sus reglas de seguridad y los datos adicionales que pide a sus usuarios.

## Quién lo usa

| Rol | Qué puede hacer |
|---|---|
| Administrador del tenant | Ver y cambiar toda la configuración de su propio tenant |
| Super administrador | Lo mismo, pero solo para el tenant Plataforma Baúl |
| Usuario | Nada: no ve el menú Configuración |

Un administrador nunca puede ver ni cambiar la configuración de otro tenant.

## Pantallas

### Identidad

- **Cómo llegar:** Configuración → Identidad
- **Qué muestra:** el código, el nombre, la razón social y el RUC de la organización.
- **Botones:** **Guardar** — guarda los cambios.

### Marca

- **Cómo llegar:** Configuración → Marca
- **Qué muestra:** los colores, el texto de login y las imágenes del borrador de la marca.
- **Botones:**
  - **Guardar borrador** — guarda colores y texto en el borrador.
  - **Subir Logo**, **Subir Ícono**, **Subir Favicon** — guardan una imagen en el borrador.
  - **Quitar Logo**, **Quitar Ícono**, **Quitar Favicon** — quitan la imagen del borrador.
  - **Ver vista previa** — muestra cómo quedará la marca antes de publicarla.
  - **Publicar** — hace visibles los cambios para todos.
  - **Descartar borrador** — deshace los cambios que aún no se publicaron.

### Vista previa de la marca

- **Cómo llegar:** Configuración → Marca → **Ver vista previa**
- **Qué muestra:** una página de ejemplo con los colores, el logo y el texto del borrador.
- **Botones:** **Volver a Marca** y **Publicar**.

### Preferencias

- **Cómo llegar:** Configuración → Preferencias
- **Qué muestra:** la zona horaria y el idioma de la organización.
- **Botones:** **Guardar**.

### Seguridad

- **Cómo llegar:** Configuración → Seguridad
- **Qué muestra:** las reglas de inicio de sesión y la política de contraseñas.
- **Botones:** **Guardar**.

### Campos personalizados

- **Cómo llegar:** Configuración → Campos personalizados
- **Qué muestra:** los datos adicionales que la organización pide para cada usuario.
- **Botones:** **Agregar campo**, **Guardar** (en cada campo) y **Eliminar** (en cada campo).

### Auditoría

- **Cómo llegar:** Configuración → Auditoría
- **Qué muestra:** quién cambió qué y cuándo, del cambio más reciente al más antiguo.
- **Botones:** **Ver** (abre el detalle de un cambio), **Anterior** y **Siguiente**.

### Eventos de seguridad

- **Cómo llegar:** Configuración → Eventos de seguridad
- **Qué muestra:** ingresos, intentos fallidos, bloqueos, verificación en dos pasos y cambios de rol, del más reciente al más antiguo.
- **Botones:** **Anterior** y **Siguiente**.

## Reglas

### Identidad

- El código no se puede cambiar.
- El nombre debe tener entre 2 y 120 caracteres.
- El RUC es opcional; si se escribe, debe tener 11 dígitos y no puede repetirse en otro tenant.

### Marca

- Los cambios se guardan primero en un **borrador**. Nadie más los ve hasta hacer clic en **Publicar**.
- Los colores deben poder leerse bien (norma de accesibilidad WCAG AA):
  - El **color primario** se usa en títulos y enlaces: debe ser oscuro (contraste mínimo 4.5:1 sobre blanco).
  - El **color secundario** y el **color de acento** se usan como fondo de paneles y botones: no pueden
    ser casi blancos (contraste mínimo 3:1 sobre blanco).
  - El color del texto que va encima de cada color (blanco o negro) lo elige Baúl automáticamente.
- Imágenes: solo PNG, JPG o WebP, de hasta 512 KB y 1024 × 1024 píxeles. **No se aceptan archivos SVG.**
- El ícono y el favicon deben ser cuadrados.
- Toda imagen se convierte a PNG al subirla; así se eliminan datos ocultos del archivo original.
- El texto de login admite hasta 500 caracteres.
- Después de publicar, los demás usuarios pueden tardar hasta 1 minuto en ver la marca nueva.

### Preferencias

- La zona horaria debe ser un nombre oficial, por ejemplo `America/Lima` o `Europe/Madrid`.
- Los idiomas disponibles son Español e English.

### Seguridad

| Opción | Valores permitidos | Valor inicial |
|---|---|---|
| Duración de la sesión (minutos) | 5 a 1440 | 480 |
| Intentos fallidos permitidos | 3 a 10 | 5 |
| Tiempo de bloqueo (minutos) | 1 a 1440 | 15 |
| Longitud mínima de la contraseña | 12 a 128 | 12 |
| Exigir al menos una mayúscula | Sí / No | Sí |
| Exigir al menos un número | Sí / No | Sí |
| Exigir al menos un símbolo | Sí / No | No |
| Exigir verificación en dos pasos (MFA) | Sí / No | No |

Estas reglas se aplicarán al inicio de sesión cuando esa función esté disponible.

### Campos personalizados

- Máximo 30 campos por tenant.
- La **clave** es el nombre interno: empieza con una letra minúscula y solo usa minúsculas, números y
  guion bajo. No se puede cambiar después. Tampoco se puede cambiar el **tipo**.
- Tipos disponibles: Texto, Número, Fecha y Lista.
- Un campo de tipo Lista necesita entre 1 y 50 opciones, una por línea, de hasta 80 caracteres cada una.
- El **orden** (de 0 a 1000) define en qué posición aparece el campo.
- Un campo que no está **Activo** deja de pedirse, pero no se borra.

### Auditoría

- Todo cambio de configuración queda registrado con fecha, usuario, dirección IP y el antes y el después.
- La auditoría no se puede editar ni borrar desde la aplicación.
- Las fechas se muestran en hora universal (UTC).

### Eventos de seguridad

- Se registran solos; no se pueden editar ni borrar desde la aplicación.
- Nunca incluyen contraseñas ni códigos.
- Cada organización ve solo sus propios eventos.

## Guías paso a paso

- [Editar la identidad del tenant](../guias/configuracion/editar-la-identidad.md)
- [Cambiar los colores y el texto de login](../guias/configuracion/cambiar-colores-y-texto-de-login.md)
- [Subir el logo, el ícono y el favicon](../guias/configuracion/subir-logo-icono-y-favicon.md)
- [Revisar y publicar la marca](../guias/configuracion/revisar-y-publicar-la-marca.md)
- [Cambiar zona horaria e idioma](../guias/configuracion/cambiar-zona-horaria-e-idioma.md)
- [Definir la política de seguridad](../guias/configuracion/definir-la-politica-de-seguridad.md)
- [Administrar campos personalizados](../guias/configuracion/administrar-campos-personalizados.md)
- [Revisar la auditoría](../guias/configuracion/revisar-la-auditoria.md)
- [Revisar los eventos de seguridad](../guias/configuracion/revisar-los-eventos-de-seguridad.md)
- [Configurar el baúl de la organización](../guias/configuracion/configurar-el-baul.md) (ver también el [Manual del baúl](baul.md))

## Preguntas frecuentes

**Guardé los colores pero los usuarios siguen viendo los anteriores.**
Guardar solo actualiza el borrador. Falta hacer clic en **Publicar**.

**Baúl no me deja usar el color de mi marca.**
Ese color es demasiado claro para leerse sobre fondo blanco. Usa una variante más oscura del mismo tono.

**¿Por qué no puedo subir mi logo en SVG?**
Los archivos SVG pueden contener código. Por seguridad, Baúl solo acepta PNG, JPG y WebP.

**Veo "Inicia sesión" al entrar a Configuración.**
La pantalla necesita una sesión de administrador. El inicio de sesión llega en la siguiente etapa del proyecto.
