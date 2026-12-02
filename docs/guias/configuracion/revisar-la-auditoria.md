# Revisar la auditoría

**Módulo:** Configuración
**Quién puede hacerlo:** Administrador del tenant
**Pantalla:** Configuración → Auditoría

## Para qué sirve

Saber quién cambió la configuración de tu organización, cuándo lo hizo y qué valores había antes y después.

## Antes de empezar

- No necesitas nada. La auditoría se llena sola con cada cambio.

## Pasos

1. Entra a **Configuración** → **Auditoría**.
2. Revisa la lista: los cambios más recientes aparecen primero.
3. En la columna **Detalle**, haz clic en **Ver** para abrir el antes y el después de un cambio.
4. Usa **Anterior** y **Siguiente** para moverte entre páginas.

## Cómo leer cada columna

| Columna | Qué muestra |
|---|---|
| Fecha | Día y hora del cambio, en hora universal (UTC) |
| Acción | Qué se hizo. Ejemplos: `marca.publicar`, `seguridad.actualizar`, `campo.crear` |
| Sobre | El elemento que cambió |
| Usuario | El identificador de quien hizo el cambio, o "Sistema" |
| IP | La dirección desde la que se hizo |
| Detalle | Los valores anteriores y los nuevos |

## Cómo saber que funcionó

Ves la lista de cambios. Si todavía no hay ninguno, aparece "Todavía no hay cambios registrados."

## Si algo sale mal

| Mensaje en pantalla | Qué significa | Qué hacer |
|---|---|---|
| Acceso no permitido | Tu usuario no es administrador de este tenant | Pide acceso al administrador de tu organización |

## Guías relacionadas

- [Definir la política de seguridad](definir-la-politica-de-seguridad.md)
