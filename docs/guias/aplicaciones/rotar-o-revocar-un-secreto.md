# Rotar o revocar un secreto

**Módulo:** Aplicaciones
**Quién puede hacerlo:** Super administrador
**Pantalla:** Plataforma → Aplicaciones

## Para qué sirve

Cambiar el secreto de una aplicación confidencial sin cortar su servicio (rotar), o invalidar de
inmediato un secreto que pudo haberse filtrado (revocar).

## Antes de empezar

- Solo las aplicaciones de tipo **Confidencial** tienen secretos.
- Para rotar, acuerda con el equipo de la aplicación cuántas horas necesita para cambiar su secreto.

## Pasos

### Rotar

1. Entra a **Plataforma** → **Aplicaciones** y haz clic en el nombre de la aplicación.
2. Baja hasta **Rotar secreto**.
3. Escribe el **Periodo de gracia (horas)**: de 0 a 168. Con 0, los secretos actuales dejan de funcionar al instante.
4. Haz clic en **Rotar secreto**.
5. Copia el secreto nuevo. **No se volverá a mostrar.**
6. Entrégalo al equipo de la aplicación por un medio seguro.

### Revocar

1. Entra a la ficha de la aplicación.
2. En la tabla **Secretos**, ubica el secreto por su fecha de creación.
3. Haz clic en **Revocar** en su fila.

## Cómo saber que funcionó

- Al rotar se abre la pantalla **Secreto de la aplicación**. Al volver a la ficha, el secreto nuevo
  figura como **Vigente** y los anteriores como **En gracia hasta** la fecha indicada.
- Al revocar aparece "El secreto se revocó. Dejó de funcionar de inmediato." y la fila pasa a **Revocado**.

## Si algo sale mal

| Mensaje en pantalla | Qué significa | Qué hacer |
|---|---|---|
| El periodo de gracia debe estar entre 0 y 168 horas. | El número está fuera de rango o vacío | Corrígelo |
| Las aplicaciones públicas no usan secreto. | La aplicación es de tipo Pública | No hay nada que rotar |
| El secreto no existe o ya estaba revocado. | Ese secreto ya no estaba en uso | Recarga la ficha |

## Guías relacionadas

- [Probar la conexión y activar una aplicación](probar-y-activar-una-aplicacion.md)
- [Revisar los eventos de seguridad](../configuracion/revisar-los-eventos-de-seguridad.md)
