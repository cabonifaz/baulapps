DROP PROCEDURE IF EXISTS sp_tenant_marca_guardar_borrador;

-- Guarda colores y texto de login en el borrador de la marca. No afecta lo publicado.
CREATE PROCEDURE sp_tenant_marca_guardar_borrador(
  IN p_tenant_id        BIGINT UNSIGNED,
  IN p_actor_id         BIGINT UNSIGNED,
  IN p_ip               VARCHAR(45),
  IN p_solicitud        VARCHAR(32),
  IN p_color_primario   VARCHAR(16),
  IN p_color_secundario VARCHAR(16),
  IN p_color_acento     VARCHAR(16),
  IN p_texto_login      VARCHAR(1000)
)
BEGIN
  DECLARE v_primario   VARCHAR(16) DEFAULT UPPER(TRIM(COALESCE(p_color_primario, '')));
  DECLARE v_secundario VARCHAR(16) DEFAULT UPPER(TRIM(COALESCE(p_color_secundario, '')));
  DECLARE v_acento     VARCHAR(16) DEFAULT UPPER(TRIM(COALESCE(p_color_acento, '')));
  DECLARE v_texto      VARCHAR(1000) DEFAULT TRIM(COALESCE(p_texto_login, ''));

  DECLARE EXIT HANDLER FOR SQLEXCEPTION
  BEGIN
    ROLLBACK;
    RESIGNAL;
  END;

  IF NOT REGEXP_LIKE(v_primario, '^#[0-9A-F]{6}$')
     OR NOT REGEXP_LIKE(v_secundario, '^#[0-9A-F]{6}$')
     OR NOT REGEXP_LIKE(v_acento, '^#[0-9A-F]{6}$') THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'MARCA_COLOR_INVALIDO';
  END IF;
  IF CHAR_LENGTH(v_texto) > 500 THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'MARCA_TEXTO_LOGIN_INVALIDO';
  END IF;

  START TRANSACTION;
  IF NOT EXISTS (SELECT 1 FROM tenant_marca WHERE tenant_id = p_tenant_id AND estado = 'borrador' FOR UPDATE) THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'TENANT_NO_ENCONTRADO';
  END IF;

  UPDATE tenant_marca
     SET color_primario = v_primario, color_secundario = v_secundario, color_acento = v_acento,
         texto_login = v_texto, actualizado_en = UTC_TIMESTAMP(6)
   WHERE tenant_id = p_tenant_id AND estado = 'borrador';
  CALL sp_auditoria_registrar(p_tenant_id, p_actor_id, p_ip, p_solicitud, 'marca.guardar_borrador', 'marca',
    p_tenant_id, JSON_OBJECT('color_primario', v_primario, 'color_secundario', v_secundario,
      'color_acento', v_acento, 'texto_login', v_texto));
  COMMIT;
END;
