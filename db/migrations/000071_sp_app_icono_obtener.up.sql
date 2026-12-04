DROP PROCEDURE IF EXISTS sp_app_icono_obtener;

-- Devuelve el ícono de una app: cero o una fila. Lo ve la plataforma y cada tenant que
-- tiene la app habilitada.
CREATE PROCEDURE sp_app_icono_obtener(
  IN p_tenant_id BIGINT UNSIGNED,
  IN p_app_id    BIGINT UNSIGNED
)
BEGIN
  SELECT a.icono, a.icono_sha256
    FROM apps a
   WHERE a.id = p_app_id
     AND a.icono IS NOT NULL
     AND (p_tenant_id = 1
          OR EXISTS (SELECT 1 FROM tenant_apps ta WHERE ta.tenant_id = p_tenant_id AND ta.app_id = a.id));
END;
