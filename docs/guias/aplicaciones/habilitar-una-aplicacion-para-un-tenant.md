# Habilitar una aplicación para un tenant

**Módulo:** Aplicaciones
**Quién puede hacerlo:** Super administrador
**Pantalla:** Plataforma → Aplicaciones

## Para qué sirve

Decidir qué organizaciones pueden usar una aplicación. Solo los tenants habilitados la ven en su baúl.

## Antes de empezar

- Ten a la mano el **código** del tenant: es el que aparece en **Plataforma** → **Tenants**.
- Para que la aplicación se vea en el baúl también debe estar **Activa**.

## Pasos

1. Entra a **Plataforma** → **Aplicaciones** y haz clic en el nombre de la aplicación.
2. Baja hasta la sección **Tenants**.
3. En **Habilitar para un tenant**, escribe el **Código del tenant**.
4. Haz clic en **Habilitar**.

Para retirarla, haz clic en **Quitar** en la fila del tenant.

## Cómo saber que funcionó

Aparece el mensaje "La aplicación quedó habilitada para el tenant." y el tenant figura en la tabla.
Al quitarla, el mensaje es "Se quitó la aplicación del tenant."

## Si algo sale mal

| Mensaje en pantalla | Qué significa | Qué hacer |
|---|---|---|
| El tenant no existe. | El código está mal escrito | Cópialo de la pantalla Tenants |

## Guías relacionadas

- [Configurar el baúl de la organización](../configuracion/configurar-el-baul.md)
- [Crear un tenant](../plataforma/crear-un-tenant.md)
