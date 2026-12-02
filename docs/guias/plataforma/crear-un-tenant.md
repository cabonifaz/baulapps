# Crear un tenant

**Módulo:** Plataforma
**Quién puede hacerlo:** Super administrador
**Pantalla:** Plataforma → Tenants

## Para qué sirve

Dar de alta una organización nueva para que tenga su propio Baúl, con su dirección y su configuración.

## Antes de empezar

- Define el **código** de la organización. Será parte de su dirección y no se podrá cambiar.
- Ten a la mano el nombre, la razón social y el RUC (el RUC es opcional).

## Pasos

1. Entra a **Plataforma** → **Tenants**.
2. Baja hasta la sección **Crear tenant**.
3. Completa **Código** con minúsculas, números o guiones. Ejemplo: `acme-peru`.
4. Completa **Nombre** con el nombre que verán los usuarios.
5. Completa **Razón social** y **RUC** si los tienes.
6. Haz clic en **Crear tenant**.

## Cómo saber que funcionó

Aparece el mensaje "Se creó correctamente." y el tenant nuevo figura en la lista con el estado **Activo**.
Su dirección es `/t/<código>/`.

## Si algo sale mal

| Mensaje en pantalla | Qué significa | Qué hacer |
|---|---|---|
| El código solo admite minúsculas, números y guiones... | El código tiene mayúsculas, espacios u otros símbolos | Escríbelo solo con minúsculas, números y guiones |
| Ese código está reservado. Elige otro. | El código es una palabra que usa el sistema | Usa otro código |
| Ya existe un tenant con ese código. | Otra organización ya lo usa | Usa otro código |
| El nombre debe tener entre 2 y 120 caracteres. | El nombre está vacío o es muy largo | Corrige el nombre |
| El RUC debe tener 11 dígitos. | El RUC tiene letras o le faltan dígitos | Corrige el RUC o déjalo vacío |
| Ya existe un tenant con ese RUC. | Otra organización tiene ese RUC | Verifica el RUC |

## Guías relacionadas

- [Suspender o reactivar un tenant](suspender-o-reactivar-un-tenant.md)
- [Editar la identidad del tenant](../configuracion/editar-la-identidad.md)
