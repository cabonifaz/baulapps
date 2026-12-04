DROP PROCEDURE IF EXISTS sp_app_tenant_listar;

-- Lista los tenants que tienen habilitada una app. Solo desde el tenant de plataforma.
CREATE PROCEDURE sp_app_tenant_listar(
  IN p_tenant_id BIGINT UNSIGNED,
  IN p_app_id    BIGINT UNSIGNED
)
BEGIN
  IF p_tenant_id IS NULL OR p_tenant_id <> 1 THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'NO_AUTORIZADO';
  END IF;

  SELECT t.id, t.codigo, t.nombre, ta.visible
    FROM tenant_apps ta
    JOIN tenants t ON t.id = ta.tenant_id
   WHERE ta.app_id = p_app_id
   ORDER BY t.nombre, t.id
   LIMIT 200;
END;
