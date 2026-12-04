DROP PROCEDURE IF EXISTS sp_app_icono_guardar;

-- Guarda el ícono de una app (PNG cuadrado ya validado y re-codificado por la aplicación).
-- Solo desde el tenant de plataforma.
CREATE PROCEDURE sp_app_icono_guardar(
  IN p_tenant_id BIGINT UNSIGNED,
  IN p_actor_id  BIGINT UNSIGNED,
  IN p_ip        VARCHAR(45),
  IN p_solicitud VARCHAR(32),
  IN p_app_id    BIGINT UNSIGNED,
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

  IF p_tenant_id IS NULL OR p_tenant_id <> 1 THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'NO_AUTORIZADO';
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
  IF p_ancho <> p_alto THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'IMAGEN_DEBE_SER_CUADRADA';
  END IF;

  START TRANSACTION;
  IF NOT EXISTS (SELECT 1 FROM apps WHERE id = p_app_id FOR UPDATE) THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'APP_NO_ENCONTRADA';
  END IF;
  UPDATE apps
     SET icono = p_contenido, icono_sha256 = LOWER(p_sha256), actualizado_en = UTC_TIMESTAMP(6)
   WHERE id = p_app_id;
  CALL sp_auditoria_registrar(p_tenant_id, p_actor_id, p_ip, p_solicitud, 'app.icono.guardar', 'app', p_app_id,
    JSON_OBJECT('sha256', LOWER(p_sha256), 'bytes', OCTET_LENGTH(p_contenido)));
  COMMIT;
END;
