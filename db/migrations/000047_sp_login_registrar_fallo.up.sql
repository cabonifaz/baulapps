DROP PROCEDURE IF EXISTS sp_login_registrar_fallo;

-- Registra un intento fallido (contraseña o código MFA). Si el usuario existe, suma el
-- intento y lo bloquea temporalmente al alcanzar el máximo definido por el tenant.
CREATE PROCEDURE sp_login_registrar_fallo(
  IN p_tenant_id  BIGINT UNSIGNED,
  IN p_usuario_id BIGINT UNSIGNED,
  IN p_ip         VARCHAR(45),
  IN p_solicitud  VARCHAR(32),
  IN p_motivo     VARCHAR(64)
)
BEGIN
  DECLARE v_intentos TINYINT UNSIGNED;
  DECLARE v_maximo   TINYINT UNSIGNED;
  DECLARE v_bloqueo  SMALLINT UNSIGNED;
  DECLARE v_usuario  BIGINT UNSIGNED DEFAULT NULL;

  DECLARE EXIT HANDLER FOR SQLEXCEPTION
  BEGIN
    ROLLBACK;
    RESIGNAL;
  END;

  START TRANSACTION;
  SELECT u.id, u.intentos_fallidos + 1, s.max_intentos, s.bloqueo_minutos
    INTO v_usuario, v_intentos, v_maximo, v_bloqueo
    FROM usuarios u
    JOIN tenant_seguridad s ON s.tenant_id = u.tenant_id
   WHERE u.id = p_usuario_id AND u.tenant_id = p_tenant_id
     FOR UPDATE;

  IF v_usuario IS NOT NULL AND v_intentos >= v_maximo THEN
    UPDATE usuarios
       SET intentos_fallidos = 0, bloqueado_hasta = UTC_TIMESTAMP(6) + INTERVAL v_bloqueo MINUTE
     WHERE id = v_usuario AND tenant_id = p_tenant_id;
    DELETE FROM sesiones WHERE usuario_id = v_usuario AND tenant_id = p_tenant_id;
    CALL sp_evento_seguridad_registrar(p_tenant_id, v_usuario, p_ip, p_solicitud, 'cuenta_bloqueada',
      CONCAT(v_bloqueo, ' minutos'));
  ELSEIF v_usuario IS NOT NULL THEN
    UPDATE usuarios SET intentos_fallidos = v_intentos WHERE id = v_usuario AND tenant_id = p_tenant_id;
  END IF;

  CALL sp_evento_seguridad_registrar(p_tenant_id, v_usuario, p_ip, p_solicitud, 'login_fallido',
    COALESCE(p_motivo, ''));
  COMMIT;
END;
