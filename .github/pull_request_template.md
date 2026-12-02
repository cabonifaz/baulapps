## Qué cambia

<!-- Describe el cambio y el motivo en dos o tres líneas. -->

## Seguridad

- [ ] Cada endpoint nuevo o modificado valida la autorización en el backend.
- [ ] Toda entrada se valida; los errores al usuario son genéricos y el detalle va solo a logs.
- [ ] No hay tokens ni secretos en URL, logs, código ni `localStorage`; `.env.example` está al día.
- [ ] La lógica de negocio está en stored procedures versionados, sin SQL dinámico.
- [ ] Todo SP nuevo recibe `p_tenant_id` como primer parámetro y filtra por él.
- [ ] Hay tests de aislamiento entre tenants para la funcionalidad.
- [ ] Los eventos de seguridad relevantes quedan registrados.
- [ ] No se agregan dependencias ni servicios; o se justifica su seguridad y consumo de RAM.

## Pruebas

- [ ] Tests unitarios y de integración para cada SP y cada regla de acceso.
- [ ] `golangci-lint`, `gosec` y `govulncheck` sin hallazgos.

## Documentación

- [ ] Guía paso a paso en `docs/guias/<modulo>/<tarea>.md`.
- [ ] Manual actualizado en `docs/manuales/<modulo>.md`.
- [ ] Los nombres de menús y botones son idénticos a los de la interfaz.

Documentos creados o actualizados:

-
