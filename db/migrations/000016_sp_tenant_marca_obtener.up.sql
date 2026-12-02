DROP PROCEDURE IF EXISTS sp_tenant_marca_obtener;

-- Devuelve la marca del tenant en el estado pedido ('borrador' o 'publicada'): cero o una fila.
-- Incluye el sha256 de cada imagen ('' si no hay).
CREATE PROCEDURE sp_tenant_marca_obtener(
  IN p_tenant_id BIGINT UNSIGNED,
  IN p_estado    VARCHAR(16)
)
BEGIN
  SELECT m.color_primario, m.color_secundario, m.color_acento, m.texto_login, m.version,
         COALESCE((SELECT i.sha256 FROM tenant_imagenes i
                    WHERE i.tenant_id = m.tenant_id AND i.estado = m.estado AND i.tipo = 'logo'), '') AS logo,
         COALESCE((SELECT i.sha256 FROM tenant_imagenes i
                    WHERE i.tenant_id = m.tenant_id AND i.estado = m.estado AND i.tipo = 'icono'), '') AS icono,
         COALESCE((SELECT i.sha256 FROM tenant_imagenes i
                    WHERE i.tenant_id = m.tenant_id AND i.estado = m.estado AND i.tipo = 'favicon'), '') AS favicon
    FROM tenant_marca m
   WHERE m.tenant_id = p_tenant_id
     AND m.estado = p_estado;
END;
