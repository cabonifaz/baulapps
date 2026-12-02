# Suspender o reactivar un tenant

**Módulo:** Plataforma
**Quién puede hacerlo:** Super administrador
**Pantalla:** Plataforma → Tenants

## Para qué sirve

Bloquear el acceso de una organización a su Baúl, o devolvérselo, sin borrar ninguno de sus datos.

## Antes de empezar

- Confirma el nombre o el código del tenant que vas a suspender o reactivar.

## Pasos

1. Entra a **Plataforma** → **Tenants**.
2. Escribe el nombre o el código en **Buscar** y haz clic en **Buscar**.
3. En la fila del tenant:
   - Para bloquearlo, haz clic en **Suspender**.
   - Para devolverle el acceso, haz clic en **Reactivar**.

## Cómo saber que funcionó

Aparece el mensaje "El tenant quedó suspendido." o "El tenant quedó activo." y la columna **Estado**
muestra el valor nuevo. Las direcciones de un tenant suspendido responden "Acceso no permitido".

El cambio puede tardar hasta 30 segundos en notarse en las direcciones del tenant.

## Si algo sale mal

| Mensaje en pantalla | Qué significa | Qué hacer |
|---|---|---|
| El tenant de la plataforma no se puede suspender. | Intentaste suspender Plataforma Baúl | Ese tenant siempre debe estar activo |
| El tenant no existe. | El tenant ya no está en la lista | Vuelve a **Plataforma** → **Tenants** y búscalo otra vez |

## Guías relacionadas

- [Crear un tenant](crear-un-tenant.md)
