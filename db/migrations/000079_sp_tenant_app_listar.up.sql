DROP PROCEDURE IF EXISTS sp_tenant_app_listar;

-- Lista las apps habilitadas para el tenant con su presentación en el baúl.
CREATE PROCEDURE sp_tenant_app_listar(
  IN p_tenant_id BIGINT UNSIGNED
)
BEGIN
  SELECT a.id, a.nombre, a.descripcion, a.estado, ta.visible, ta.orden, ta.nombre_visible
    FROM tenant_apps ta
    JOIN apps a ON a.id = ta.app_id
   WHERE ta.tenant_id = p_tenant_id
   ORDER BY ta.orden, a.nombre, a.id
   LIMIT 200;
END;
