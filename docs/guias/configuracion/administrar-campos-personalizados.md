# Administrar campos personalizados

**Módulo:** Configuración
**Quién puede hacerlo:** Administrador del tenant
**Pantalla:** Configuración → Campos personalizados

## Para qué sirve

Definir datos adicionales que tu organización necesita de cada usuario, como el área de trabajo o el
número de documento.

## Antes de empezar

- Decide la **clave** de cada campo: es su nombre interno y no se puede cambiar después.
- Decide el **tipo**: Texto, Número, Fecha o Lista. Tampoco se puede cambiar después.
- Puedes tener hasta 30 campos.

## Pasos

### Agregar un campo

1. Entra a **Configuración** → **Campos personalizados**.
2. Baja hasta **Agregar campo**.
3. Completa **Clave** con minúsculas, números o guion bajo, empezando con una letra. Ejemplo: `area_trabajo`.
4. Completa **Etiqueta** con el nombre que verán las personas. Ejemplo: `Área de trabajo`.
5. Elige el **Tipo**.
6. Si el tipo es **Lista**, escribe las opciones en **Opciones**, una por línea.
7. Completa **Orden** con la posición del campo (0 va primero).
8. Marca **Obligatorio** si el dato no puede quedar vacío.
9. Haz clic en **Agregar campo**.

### Cambiar un campo

1. En la tarjeta del campo, corrige **Etiqueta**, **Opciones**, **Orden**, **Obligatorio** o **Activo**.
2. Haz clic en **Guardar**.

Desmarca **Activo** para dejar de pedir el campo sin borrarlo.

### Eliminar un campo

1. En la tarjeta del campo, haz clic en **Eliminar**.

## Cómo saber que funcionó

Aparece "Se creó correctamente.", "Los cambios se guardaron." o "Se eliminó correctamente." y la lista
de campos refleja el cambio.

## Si algo sale mal

| Mensaje en pantalla | Qué significa | Qué hacer |
|---|---|---|
| La clave debe empezar con una letra minúscula... | La clave tiene mayúsculas, espacios o símbolos | Usa solo minúsculas, números y guion bajo |
| Ya existe un campo con esa clave. | Ya creaste un campo con esa clave | Usa otra clave |
| La etiqueta debe tener entre 1 y 80 caracteres. | La etiqueta está vacía o es muy larga | Corrige la etiqueta |
| Un campo de tipo lista necesita entre 1 y 50 opciones... | Falta escribir opciones, hay demasiadas o alguna es muy larga | Corrige la lista de opciones |
| El orden debe estar entre 0 y 1000. | El valor está fuera de rango | Corrige el orden |
| Se alcanzó el máximo de 30 campos personalizados. | Ya tienes 30 campos | Elimina uno que no uses |
| El campo no existe. | El campo fue eliminado mientras lo editabas | Vuelve a **Configuración** → **Campos personalizados** |

## Guías relacionadas

- [Revisar la auditoría](revisar-la-auditoria.md)
