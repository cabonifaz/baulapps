# Manual de acceso

## Qué es

Es la puerta de entrada al Baúl de cada organización: ingresar con correo y contraseña, la
verificación en dos pasos (MFA), definir o recuperar la contraseña y cerrar la sesión.

## Quién lo usa

| Rol | Qué puede hacer |
|---|---|
| Usuario, Administrador del tenant y Super administrador | Ingresar, salir, cambiar su contraseña y configurar su verificación en dos pasos |

## Pantallas

### Ingresar

- **Cómo llegar:** la dirección de tu organización (`/t/codigo/` o `codigo.dominio`). Si no has ingresado, aparece sola.
- **Qué muestra:** el logo y el texto de bienvenida de la organización, y los campos **Correo** y **Contraseña**.
- **Botones:** **Ingresar** — inicia la sesión. **Tengo un código de acceso** — lleva a **Definir contraseña**.

### Verificación en dos pasos (al ingresar)

- **Cómo llegar:** aparece después de **Ingresar** si tienes la verificación en dos pasos activa.
- **Qué muestra:** el campo **Código** para los 6 dígitos de tu aplicación autenticadora.
- **Botones:** **Verificar** — completa el ingreso. **Cancelar** — cierra la sesión a medias.

### Definir contraseña

- **Cómo llegar:** Ingresar → **Tengo un código de acceso**
- **Qué muestra:** los campos **Correo**, **Código de acceso**, **Contraseña nueva** y **Repite la contraseña nueva**.
- **Botones:** **Guardar contraseña** — define la contraseña con el código.

### Mi cuenta

- **Cómo llegar:** clic en tu nombre, arriba a la derecha.
- **Qué muestra:** tu nombre y correo, el estado de la verificación en dos pasos y el formulario **Cambiar contraseña**.
- **Botones:** **Cambiar contraseña** — guarda la contraseña nueva. **Configurar** / **Ver detalle** — abre la verificación en dos pasos.

### Verificación en dos pasos (configuración)

- **Cómo llegar:** Mi cuenta → **Configurar**
- **Qué muestra:** el código QR y la clave para tu aplicación autenticadora, o el aviso de que ya está activa.
- **Botones:** **Configurar** — genera el código QR. **Activar** — confirma con el primer código. **Salir** — cierra la sesión.

El botón **Salir** está siempre arriba a la derecha.

## Reglas

- La contraseña debe cumplir la política de tu organización (longitud mínima y, si se exige,
  mayúscula, número o símbolo). La pantalla muestra los requisitos.
- Tras varios intentos fallidos seguidos la cuenta se **bloquea por un tiempo**. La cantidad de
  intentos y el tiempo los define cada organización. Un código de acceso la desbloquea.
- Por seguridad, el mensaje de error es siempre el mismo ("Correo o contraseña incorrectos."):
  no indica si el correo existe ni si la cuenta está bloqueada.
- La sesión se cierra sola al cumplirse el tiempo definido por tu organización.
- Cada código de la aplicación autenticadora sirve una sola vez.
- Si tu organización exige la verificación en dos pasos, no podrás usar el Baúl hasta configurarla.
- Para cambiar de teléfono, un administrador debe restablecer tu verificación en dos pasos.
- Al cambiar tu contraseña se cierran tus sesiones en otros dispositivos.
- Tu sesión vale solo para tu organización.

## Guías paso a paso

- [Ingresar al Baúl](../guias/acceso/ingresar.md)
- [Definir o recuperar la contraseña](../guias/acceso/definir-o-recuperar-la-contrasena.md)
- [Cambiar mi contraseña](../guias/acceso/cambiar-mi-contrasena.md)
- [Activar la verificación en dos pasos](../guias/acceso/activar-la-verificacion-en-dos-pasos.md)

## Preguntas frecuentes

**Olvidé mi contraseña.**
Pide un código de acceso a tu administrador y sigue la guía [Definir o recuperar la contraseña](../guias/acceso/definir-o-recuperar-la-contrasena.md).

**¿Qué aplicación autenticadora puedo usar?**
Cualquiera compatible con códigos de 6 dígitos: Google Authenticator, Microsoft Authenticator, Authy, 1Password u otra.

**Perdí mi teléfono.**
Pide a tu administrador que restablezca tu verificación en dos pasos.
