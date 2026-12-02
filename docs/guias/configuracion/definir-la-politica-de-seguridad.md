# Definir la política de seguridad

**Módulo:** Configuración
**Quién puede hacerlo:** Administrador del tenant
**Pantalla:** Configuración → Seguridad

## Para qué sirve

Decidir qué tan estrictas son las reglas de acceso de tu organización: verificación en dos pasos,
duración de la sesión, bloqueo por intentos fallidos y requisitos de las contraseñas.

## Antes de empezar

- Acuerda las reglas con el responsable de seguridad de tu organización.

## Pasos

1. Entra a **Configuración** → **Seguridad**.
2. En **Inicio de sesión**:
   - Marca **Exigir verificación en dos pasos (MFA) a todos los usuarios** si quieres hacerla obligatoria.
   - Completa **Duración de la sesión (minutos)** con un valor entre 5 y 1440.
   - Completa **Intentos fallidos permitidos** con un valor entre 3 y 10.
   - Completa **Tiempo de bloqueo (minutos)** con un valor entre 1 y 1440.
3. En **Política de contraseñas**:
   - Completa **Longitud mínima** con un valor entre 12 y 128.
   - Marca lo que quieras exigir: **Exigir al menos una mayúscula**, **Exigir al menos un número**,
     **Exigir al menos un símbolo**.
4. Haz clic en **Guardar**.

## Cómo saber que funcionó

Aparece el mensaje "Los cambios se guardaron." Las reglas se aplicarán al inicio de sesión cuando esa
función esté disponible.

## Si algo sale mal

| Mensaje en pantalla | Qué significa | Qué hacer |
|---|---|---|
| La duración de la sesión debe estar entre 5 y 1440 minutos. | El valor está fuera de rango o no es un número | Corrige el valor |
| La longitud mínima de la contraseña debe estar entre 12 y 128. | El valor está fuera de rango | Corrige el valor |
| Los intentos permitidos deben estar entre 3 y 10. | El valor está fuera de rango | Corrige el valor |
| El tiempo de bloqueo debe estar entre 1 y 1440 minutos. | El valor está fuera de rango | Corrige el valor |

## Guías relacionadas

- [Revisar la auditoría](revisar-la-auditoria.md)
