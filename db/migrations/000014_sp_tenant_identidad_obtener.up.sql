DROP PROCEDURE IF EXISTS sp_tenant_identidad_obtener;

-- Devuelve la identidad del tenant: cero o una fila.
CREATE PROCEDURE sp_tenant_identidad_obtener(
  IN p_tenant_id BIGINT UNSIGNED
)
BEGIN
  SELECT id, codigo, nombre, razon_social, COALESCE(ruc, '') AS ruc, estado
    FROM tenants
   WHERE id = p_tenant_id;
END;
