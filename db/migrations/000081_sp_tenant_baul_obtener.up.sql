DROP PROCEDURE IF EXISTS sp_tenant_baul_obtener;

-- Devuelve las preferencias del baúl del tenant: cero o una fila.
CREATE PROCEDURE sp_tenant_baul_obtener(
  IN p_tenant_id BIGINT UNSIGNED
)
BEGIN
  SELECT ocultar_apps_sin_acceso FROM tenant_preferencias WHERE tenant_id = p_tenant_id;
END;
