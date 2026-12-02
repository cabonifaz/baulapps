DROP PROCEDURE IF EXISTS sp_tenant_preferencias_obtener;

-- Devuelve las preferencias del tenant: cero o una fila.
CREATE PROCEDURE sp_tenant_preferencias_obtener(
  IN p_tenant_id BIGINT UNSIGNED
)
BEGIN
  SELECT zona_horaria, idioma
    FROM tenant_preferencias
   WHERE tenant_id = p_tenant_id;
END;
