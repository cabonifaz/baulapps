# Manual de aplicaciones

## Qué es

Es el registro de las aplicaciones que usan el inicio de sesión de Baúl. Cada aplicación registrada
puede habilitarse para una o varias organizaciones (tenants) y aparece en el baúl de sus usuarios.

## Quién lo usa

| Rol | Qué puede hacer |
|---|---|
| Super administrador | Registrar aplicaciones, editar sus datos, probar la conexión, activarlas o desactivarlas, rotar y revocar secretos, y habilitarlas para cada tenant |
| Administrador del tenant | Decidir cómo se ven en su baúl las aplicaciones que tiene habilitadas (ver [Manual del baúl](baul.md)) |

## Pantallas

### Aplicaciones

- **Cómo llegar:** Plataforma → Aplicaciones
- **Qué muestra:** la lista de aplicaciones con su tipo, estado, si su conexión ya fue probada y en
  cuántos tenants está habilitada. Debajo, el formulario **Registrar aplicación**.
- **Botones:**
  - **Buscar** — filtra la lista por nombre.
  - **Registrar aplicación** — da de alta la aplicación con los datos del formulario.
  - **Anterior** / **Siguiente** — cambian de página cuando hay más de 25 aplicaciones.

### Ficha de la aplicación

- **Cómo llegar:** Plataforma → Aplicaciones → clic en el nombre de la aplicación
- **Qué muestra:** el estado de la aplicación y las secciones **Estado**, **Datos**, **Ícono**,
  **Variables para la aplicación**, **Secretos** (solo en las confidenciales) y **Tenants**.
- **Botones:**
  - **Probar conexión** — hace una consulta de prueba a la aplicación.
  - **Activar** / **Desactivar** — muestra u oculta la aplicación en todos los baúles.
  - **Guardar** — guarda los cambios de la sección **Datos**.
  - **Subir ícono** — reemplaza el ícono de la aplicación.
  - **Rotar secreto** — emite un secreto nuevo.
  - **Revocar** — invalida un secreto de inmediato.
  - **Habilitar** — habilita la aplicación para el tenant del código escrito.
  - **Quitar** — le quita la aplicación a ese tenant.

### Secreto de la aplicación

- **Cómo llegar:** aparece sola después de **Registrar aplicación** (en las confidenciales) y de **Rotar secreto**
- **Qué muestra:** el secreto recién emitido y el bloque de variables para copiar.
- **Botones:** **Volver** — regresa a la ficha de la aplicación.

## Reglas

- Hay dos tipos de aplicación. **Confidencial**: tiene servidor propio y guarda un secreto.
  **Pública**: corre en el navegador o en el móvil y no usa secreto. El tipo no se puede cambiar.
- El **secreto se muestra una sola vez**. Baúl guarda solo su huella: si se pierde, hay que rotarlo.
- Todas las direcciones deben empezar con `https://`. Las **Redirect URIs** deben ser exactas (sin
  comodines ni `#`), una por línea, entre 1 y 10.
- Una aplicación nace **Inactiva**. Para activarla es obligatorio que **Probar conexión** haya
  salido bien y, si es confidencial, que tenga un secreto vigente.
- Si se cambia la **URL de consulta de acceso**, la aplicación vuelve a quedar inactiva y sin probar.
- Al **rotar** un secreto, los anteriores siguen funcionando durante el periodo de gracia (de 0 a
  168 horas) y luego vencen solos. **Revocar** no tiene periodo de gracia.
- Una aplicación aparece en el baúl de un tenant solo si está **Activa**, está **habilitada** para
  ese tenant y el administrador del tenant la mantiene **visible**.
- **Desactivar** saca la aplicación de todos los baúles al instante.
- El ícono debe ser cuadrado: PNG, JPG o WebP, máximo 512 KB y 1024 × 1024 píxeles. No se aceptan SVG.
- Todo lo que se hace aquí queda en la **Auditoría** del tenant Plataforma Baúl; activar, desactivar,
  rotar y revocar quedan además en **Eventos de seguridad**.

## Guías paso a paso

- [Registrar una aplicación](../guias/aplicaciones/registrar-una-aplicacion.md)
- [Probar la conexión y activar una aplicación](../guias/aplicaciones/probar-y-activar-una-aplicacion.md)
- [Rotar o revocar un secreto](../guias/aplicaciones/rotar-o-revocar-un-secreto.md)
- [Habilitar una aplicación para un tenant](../guias/aplicaciones/habilitar-una-aplicacion-para-un-tenant.md)
- Para el equipo que desarrolla la aplicación: [Integración de aplicaciones](integracion-de-aplicaciones.md)

## Preguntas frecuentes

**Perdí el secreto de una aplicación. ¿Puedo verlo de nuevo?**
No. Rota el secreto y entrega el nuevo al equipo de la aplicación.

**Activé la aplicación pero un tenant no la ve.**
Revisa en la sección **Tenants** que esté habilitada para ese tenant, y pide a su administrador que
confirme en **Configuración → Baúl** que está marcada como visible.

**La aplicación aparece en el baúl como "No pudimos consultar esta aplicación".**
La aplicación no está respondiendo la consulta de acceso. Usa **Probar conexión** para confirmarlo y
avisa a su equipo.
