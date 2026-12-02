DROP PROCEDURE IF EXISTS sp_tenant_imagen_guardar_borrador;

-- Guarda una imagen (ya validada y re-codificada a PNG por la aplicación) en el borrador de la marca.
CREATE PROCEDURE sp_tenant_imagen_guardar_borrador(
  IN p_tenant_id BIGINT UNSIGNED,
  IN p_actor_id  BIGINT UNSIGNED,
  IN p_ip        VARCHAR(45),
  IN p_solicitud VARCHAR(32),
  IN p_tipo      VARCHAR(16),
  IN p_contenido MEDIUMBLOB,
  IN p_sha256    VARCHAR(64),
  IN p_ancho     INT UNSIGNED,
  IN p_alto      INT UNSIGNED
)
BEGIN
  DECLARE EXIT HANDLER FOR SQLEXCEPTION
  BEGIN
    ROLLBACK;
    RESIGNAL;
  END;

  IF p_tipo IS NULL OR p_tipo NOT IN ('logo', 'icono', 'favicon') THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'IMAGEN_TIPO_INVALIDO';
  END IF;
  IF p_contenido IS NULL OR OCTET_LENGTH(p_contenido) NOT BETWEEN 1 AND 524288 THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'IMAGEN_PESO_INVALIDO';
  END IF;
  IF LEFT(p_contenido, 8) <> x'89504E470D0A1A0A' THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'IMAGEN_FORMATO_INVALIDO';
  END IF;
  IF LOWER(COALESCE(p_sha256, '')) <> SHA2(p_contenido, 256) THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'IMAGEN_HUELLA_INVALIDA';
  END IF;
  IF COALESCE(p_ancho, 0) NOT BETWEEN 1 AND 1024 OR COALESCE(p_alto, 0) NOT BETWEEN 1 AND 1024 THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'IMAGEN_DIMENSIONES_INVALIDAS';
  END IF;
  IF p_tipo IN ('icono', 'favicon') AND p_ancho <> p_alto THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'IMAGEN_DEBE_SER_CUADRADA';
  END IF;

  START TRANSACTION;
  IF NOT EXISTS (SELECT 1 FROM tenant_marca WHERE tenant_id = p_tenant_id AND estado = 'borrador' FOR UPDATE) THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'TENANT_NO_ENCONTRADO';
  END IF;

  DELETE FROM tenant_imagenes WHERE tenant_id = p_tenant_id AND tipo = p_tipo AND estado = 'borrador';
  INSERT INTO tenant_imagenes (tenant_id, tipo, estado, contenido, mime, sha256, ancho, alto)
  VALUES (p_tenant_id, p_tipo, 'borrador', p_contenido, 'image/png', LOWER(p_sha256), p_ancho, p_alto);

  CALL sp_auditoria_registrar(p_tenant_id, p_actor_id, p_ip, p_solicitud, 'marca.imagen.guardar_borrador',
    'marca', p_tenant_id, JSON_OBJECT('tipo', p_tipo, 'sha256', LOWER(p_sha256),
      'bytes', OCTET_LENGTH(p_contenido), 'ancho', p_ancho, 'alto', p_alto));
  COMMIT;
END;
