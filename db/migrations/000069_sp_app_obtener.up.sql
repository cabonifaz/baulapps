DROP PROCEDURE IF EXISTS sp_app_obtener;

-- Devuelve una app con sus direcciones de retorno (arreglo JSON): cero o una fila.
-- Solo desde el tenant de plataforma.
CREATE PROCEDURE sp_app_obtener(
  IN p_tenant_id BIGINT UNSIGNED,
  IN p_app_id    BIGINT UNSIGNED
)
BEGIN
  IF p_tenant_id IS NULL OR p_tenant_id <> 1 THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'NO_AUTORIZADO';
  END IF;

  SELECT a.id, a.client_id, a.nombre, a.descripcion, a.tipo, a.url_inicio, a.url_logout, a.url_acceso,
         a.estado, a.probada_en IS NOT NULL AS probada, COALESCE(a.icono_sha256, '') AS icono_sha256,
         COALESCE((SELECT CAST(JSON_ARRAYAGG(u.uri) AS CHAR)
                     FROM (SELECT uri FROM app_redirect_uris WHERE app_id = p_app_id ORDER BY id LIMIT 10) AS u),
                  '[]') AS redirect_uris
    FROM apps a
   WHERE a.id = p_app_id;
END;
