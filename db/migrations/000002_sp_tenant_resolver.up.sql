DROP PROCEDURE IF EXISTS sp_tenant_resolver;

-- Resuelve un tenant por su código público (subdominio o /t/{codigo}).
-- Excepción documentada a la regla p_tenant_id: es el SP que averigua el tenant.
-- Devuelve cero o una fila.
CREATE PROCEDURE sp_tenant_resolver(
  IN p_codigo VARCHAR(32) CHARACTER SET ascii
)
BEGIN
  SELECT id, codigo, nombre, estado
    FROM tenants
   WHERE codigo = p_codigo COLLATE ascii_bin
   LIMIT 1;
END;
