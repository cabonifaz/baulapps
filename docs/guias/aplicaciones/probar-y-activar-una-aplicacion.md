# Probar la conexión y activar una aplicación

**Módulo:** Aplicaciones
**Quién puede hacerlo:** Super administrador
**Pantalla:** Plataforma → Aplicaciones

## Para qué sirve

Comprobar que la aplicación responde bien a Baúl y, recién entonces, dejarla visible en los baúles.

## Antes de empezar

- La aplicación debe estar registrada. Si no, sigue [Registrar una aplicación](registrar-una-aplicacion.md).
- El equipo de la aplicación ya debe haber configurado las variables y publicado su consulta de acceso.

## Pasos

1. Entra a **Plataforma** → **Aplicaciones**.
2. Haz clic en el nombre de la aplicación.
3. En la sección **Estado**, haz clic en **Probar conexión**.
4. Espera el mensaje "La prueba de conexión fue exitosa. Ya puedes activar la aplicación."
5. Haz clic en **Activar**.

Para sacarla de todos los baúles más adelante, haz clic en **Desactivar** en la misma sección.

## Cómo saber que funcionó

Aparece el mensaje "La aplicación quedó activa." y junto al nombre se lee **Activa** y **Conexión probada**.

## Si algo sale mal

| Mensaje en pantalla | Qué significa | Qué hacer |
|---|---|---|
| La prueba de conexión falló: no se pudo conectar con la aplicación. | La dirección no existe, está caída o apunta a una red interna | Revisa la **URL de consulta de acceso** con el equipo de la aplicación |
| La prueba de conexión falló: la aplicación no respondió a tiempo. | Tardó más de 5 segundos | Pide al equipo que revise su servicio |
| La prueba de conexión falló: la aplicación respondió, pero no con el formato esperado. | Respondió un error o un contenido distinto al acordado | Comparte con el equipo el [Manual de integración de aplicaciones](../../manuales/integracion-de-aplicaciones.md) |
| Antes de activar la aplicación debes probar la conexión con éxito. | Todavía no hay una prueba exitosa, o cambió la URL de consulta de acceso | Haz clic en **Probar conexión** |
| La aplicación no tiene un secreto vigente. Rota el secreto antes de activarla. | Todos sus secretos vencieron o fueron revocados | Sigue [Rotar o revocar un secreto](rotar-o-revocar-un-secreto.md) |

## Guías relacionadas

- [Habilitar una aplicación para un tenant](habilitar-una-aplicacion-para-un-tenant.md)
- [Rotar o revocar un secreto](rotar-o-revocar-un-secreto.md)
