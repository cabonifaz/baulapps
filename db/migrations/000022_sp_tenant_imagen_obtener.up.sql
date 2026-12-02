DROP PROCEDURE IF EXISTS sp_tenant_imagen_obtener;

-- Devuelve una imagen de la marca del tenant: cero o una fila.
CREATE PROCEDURE sp_tenant_imagen_obtener(
  IN p_tenant_id BIGINT UNSIGNED,
  IN p_tipo      VARCHAR(16),
  IN p_estado    VARCHAR(16)
)
BEGIN
  SELECT contenido, mime, sha256
    FROM tenant_imagenes
   WHERE tenant_id = p_tenant_id
     AND tipo = p_tipo
     AND estado = p_estado;
END;
