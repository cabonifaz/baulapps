DROP PROCEDURE IF EXISTS sp_mfa_registrar_uso;

-- Registra el uso de un código TOTP que la aplicación ya validó. p_paso es el intervalo
-- de 30 segundos del código: debe ser mayor al último usado, así un código no sirve dos
-- veces. El primer uso activa el MFA.
CREATE PROCEDURE sp_mfa_registrar_uso(
  IN p_tenant_id  BIGINT UNSIGNED,
  IN p_usuario_id BIGINT UNSIGNED,
  IN p_ip         VARCHAR(45),
  IN p_solicitud  VARCHAR(32),
  IN p_paso       BIGINT UNSIGNED
)
BEGIN
  DECLARE v_confirmado TINYINT DEFAULT NULL;
  DECLARE v_ultimo     BIGINT UNSIGNED;

  DECLARE EXIT HANDLER FOR SQLEXCEPTION
  BEGIN
    ROLLBACK;
    RESIGNAL;
  END;

  START TRANSACTION;
  SELECT confirmado, ultimo_paso INTO v_confirmado, v_ultimo
    FROM usuario_mfa WHERE usuario_id = p_usuario_id AND tenant_id = p_tenant_id FOR UPDATE;
  IF v_confirmado IS NULL THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'MFA_NO_CONFIGURADO';
  END IF;
  IF p_paso IS NULL OR p_paso <= v_ultimo THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'MFA_CODIGO_REUTILIZADO';
  END IF;

  UPDATE usuario_mfa SET confirmado = 1, ultimo_paso = p_paso
   WHERE usuario_id = p_usuario_id AND tenant_id = p_tenant_id;
  IF v_confirmado = 0 THEN
    CALL sp_evento_seguridad_registrar(p_tenant_id, p_usuario_id, p_ip, p_solicitud, 'mfa_activado', '');
  ELSE
    CALL sp_evento_seguridad_registrar(p_tenant_id, p_usuario_id, p_ip, p_solicitud, 'mfa_verificado', '');
  END IF;
  COMMIT;
END;
