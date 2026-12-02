# Revisar los eventos de seguridad

**Módulo:** Configuración
**Quién puede hacerlo:** Administrador del tenant
**Pantalla:** Configuración → Eventos de seguridad

## Para qué sirve

Ver quién ingresó, qué intentos fallaron, qué cuentas se bloquearon y qué cambios de rol hubo en tu organización.

## Antes de empezar

- No necesitas nada.

## Pasos

1. Entra a **Configuración** → **Eventos de seguridad**.
2. Revisa la lista: los eventos más recientes están arriba.
3. Usa **Anterior** y **Siguiente** para ver más.

## Cómo saber que funcionó

Ves una tabla con **Fecha**, **Evento**, **Usuario**, **IP** y **Detalle**. Los eventos más comunes:

| Evento | Qué significa |
|---|---|
| login_exitoso | Una persona ingresó |
| login_fallido | Un intento de ingreso falló; el detalle dice por qué |
| cuenta_bloqueada | La cuenta se bloqueó por intentos fallidos |
| sesion_cerrada | La persona hizo clic en **Salir** |
| codigo_acceso_generado | Un administrador generó un código de acceso |
| codigo_acceso_fallido | Alguien escribió un código de acceso incorrecto |
| clave_definida_con_codigo / clave_cambiada | La persona definió o cambió su contraseña |
| mfa_activado / mfa_verificado / mfa_restablecido | Cambios y usos de la verificación en dos pasos |
| rol_cambiado / estado_cambiado | Un administrador cambió el rol o el estado de la persona |

## Si algo sale mal

| Mensaje en pantalla | Qué significa | Qué hacer |
|---|---|---|
| Todavía no hay eventos registrados. | Nadie ha ingresado aún | No hay nada que hacer |
| Usuario "Desconocido" | El intento usó un correo que no existe | Si se repite desde la misma IP, puede ser un intento de adivinar cuentas |

## Guías relacionadas

- [Revisar la auditoría](revisar-la-auditoria.md)
- [Definir la política de seguridad](definir-la-politica-de-seguridad.md)
