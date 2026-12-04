DROP PROCEDURE IF EXISTS sp_baul_listar;

-- Lista las apps que muestra el baúl del tenant: habilitadas, visibles y activas.
CREATE PROCEDURE sp_baul_listar(
  IN p_tenant_id BIGINT UNSIGNED
)
BEGIN
  SELECT a.id, a.client_id, COALESCE(NULLIF(ta.nombre_visible, ''), a.nombre) AS nombre, a.descripcion,
         a.url_inicio, a.url_acceso, COALESCE(a.icono_sha256, '') AS icono_sha256
    FROM tenant_apps ta
    JOIN apps a ON a.id = ta.app_id
   WHERE ta.tenant_id = p_tenant_id
     AND ta.visible = 1
     AND a.estado = 'activa'
   ORDER BY ta.orden, nombre, a.id
   LIMIT 100;
END;
