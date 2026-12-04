# Registrar una aplicación

**Módulo:** Aplicaciones
**Quién puede hacerlo:** Super administrador
**Pantalla:** Plataforma → Aplicaciones

## Para qué sirve

Dar de alta una aplicación para que pueda usar el inicio de sesión de Baúl y aparecer en los baúles.

## Antes de empezar

- Pide al equipo de la aplicación sus direcciones: la de inicio, las de retorno (Redirect URIs), la
  de logout (opcional) y la de consulta de acceso (`/api/sso/access`).
- Todas deben empezar con `https://`.
- Define con ellos si es **confidencial** (tiene servidor) o **pública** (navegador o móvil).

## Pasos

1. Entra a **Plataforma** → **Aplicaciones**.
2. Baja hasta **Registrar aplicación**.
3. Completa **Nombre** y, si quieres, **Descripción**.
4. Completa **URL de inicio** con la dirección que abrirá el botón Abrir del baúl.
5. Escribe en **Redirect URIs** las direcciones de retorno, una por línea.
6. Completa **URL de logout** (opcional) y **URL de consulta de acceso**.
7. Elige el **Tipo**.
8. Haz clic en **Registrar aplicación**.
9. Si es confidencial, copia el secreto y el bloque de variables que aparecen. **No se volverán a mostrar.**
10. Entrega las variables al equipo de la aplicación por un medio seguro.

## Cómo saber que funcionó

- Aplicación confidencial: se abre la pantalla **Secreto de la aplicación**.
- Aplicación pública: se abre su ficha con el mensaje "La aplicación se registró. Prueba la conexión antes de activarla."

La aplicación queda **Inactiva** hasta que pruebes la conexión y la actives.

## Si algo sale mal

| Mensaje en pantalla | Qué significa | Qué hacer |
|---|---|---|
| Ya existe una aplicación con ese nombre. | El nombre está repetido | Usa otro nombre |
| El nombre debe tener entre 2 y 80 caracteres. | El nombre está vacío o es muy largo | Corrígelo |
| La URL de inicio debe ser una dirección https completa, de hasta 500 caracteres. | La dirección no empieza con `https://` o está mal escrita | Corrígela |
| La URL de consulta de acceso debe ser una dirección https completa, de hasta 500 caracteres. | Igual que el anterior, en ese campo | Corrígela |
| Escribe entre 1 y 10 direcciones de retorno, una por línea. | El campo Redirect URIs está vacío o tiene más de 10 | Ajusta la lista |
| Cada dirección de retorno debe ser una dirección https completa, sin #, de hasta 500 caracteres. | Una de las direcciones no es válida | Revísalas una por una |
| Hay una dirección de retorno repetida. | Escribiste dos veces la misma dirección | Borra la repetida |

## Guías relacionadas

- [Probar la conexión y activar una aplicación](probar-y-activar-una-aplicacion.md)
- [Habilitar una aplicación para un tenant](habilitar-una-aplicacion-para-un-tenant.md)
- [Manual de integración de aplicaciones](../../manuales/integracion-de-aplicaciones.md)
