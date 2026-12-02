DROP PROCEDURE IF EXISTS sp_sesion_promover;

-- Completa el segundo factor: reemplaza la sesión actual por una nueva (identificador
-- regenerado) marcada como verificada y con la duración definida por el tenant.
-- La aplicación ya validó el código TOTP y lo registró con sp_mfa_registrar_uso.
CREATE PROCEDURE sp_sesion_promover(
  IN p_tenant_id        BIGINT UNSIGNED,
  IN p_ip               VARCHAR(45),
  IN p_solicitud        VARCHAR(32),
  IN p_id_hash_anterior VARCHAR(64),
  IN p_id_hash_nuevo    VARCHAR(64),
  IN p_agente           VARCHAR(1024)
)
BEGIN
  DECLARE v_usuario  BIGINT UNSIGNED DEFAULT NULL;
  DECLARE v_minutos  INT;
  DECLARE v_anterior VARCHAR(64) CHARACTER SET ascii COLLATE ascii_bin
                     DEFAULT CONVERT(COALESCE(p_id_hash_anterior, '') USING ascii);

  DECLARE EXIT HANDLER FOR SQLEXCEPTION
  BEGIN
    ROLLBACK;
    RESIGNAL;
  END;

  IF NOT REGEXP_LIKE(COALESCE(p_id_hash_nuevo, ''), '^[0-9a-f]{64}$', 'c') THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'SESION_INVALIDA';
  END IF;

  START TRANSACTION;
  SELECT s.usuario_id, ts.sesion_minutos INTO v_usuario, v_minutos
    FROM sesiones s
    JOIN usuarios u ON u.id = s.usuario_id AND u.tenant_id = s.tenant_id AND u.estado = 'activo'
    JOIN tenant_seguridad ts ON ts.tenant_id = s.tenant_id
   WHERE s.id_hash = v_anterior AND s.tenant_id = p_tenant_id AND s.expira_en > UTC_TIMESTAMP(6)
     FOR UPDATE;
  IF v_usuario IS NULL THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'SESION_INVALIDA';
  END IF;
  IF NOT EXISTS (SELECT 1 FROM usuario_mfa
                  WHERE usuario_id = v_usuario AND tenant_id = p_tenant_id AND confirmado = 1) THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'MFA_NO_CONFIGURADO';
  END IF;

  DELETE FROM sesiones WHERE id_hash = v_anterior AND tenant_id = p_tenant_id;
  INSERT INTO sesiones (id_hash, tenant_id, usuario_id, mfa_verificado, ip, agente, expira_en)
  VALUES (p_id_hash_nuevo, p_tenant_id, v_usuario, 1, COALESCE(p_ip, ''), LEFT(COALESCE(p_agente, ''), 255),
          UTC_TIMESTAMP(6) + INTERVAL v_minutos MINUTE);
  UPDATE usuarios SET intentos_fallidos = 0, ultimo_acceso_en = UTC_TIMESTAMP(6)
   WHERE id = v_usuario AND tenant_id = p_tenant_id;
  CALL sp_evento_seguridad_registrar(p_tenant_id, v_usuario, p_ip, p_solicitud, 'login_exitoso', 'con MFA');
  COMMIT;
END;
