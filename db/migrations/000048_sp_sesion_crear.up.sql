DROP PROCEDURE IF EXISTS sp_sesion_crear;

-- Abre la sesión de un usuario cuya contraseña ya verificó la aplicación. Si el usuario
-- tiene MFA activo, la sesión nace pendiente (10 minutos, sin acceso) hasta que
-- sp_sesion_promover la complete. Devuelve una fila: requiere_mfa.
CREATE PROCEDURE sp_sesion_crear(
  IN p_tenant_id  BIGINT UNSIGNED,
  IN p_usuario_id BIGINT UNSIGNED,
  IN p_ip         VARCHAR(45),
  IN p_solicitud  VARCHAR(32),
  IN p_id_hash    VARCHAR(64),
  IN p_agente     VARCHAR(1024)
)
BEGIN
  DECLARE v_usuario BIGINT UNSIGNED DEFAULT NULL;
  DECLARE v_minutos INT;
  DECLARE v_mfa     TINYINT DEFAULT 0;

  DECLARE EXIT HANDLER FOR SQLEXCEPTION
  BEGIN
    ROLLBACK;
    RESIGNAL;
  END;

  IF NOT REGEXP_LIKE(COALESCE(p_id_hash, ''), '^[0-9a-f]{64}$', 'c') THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'SESION_INVALIDA';
  END IF;

  START TRANSACTION;
  SELECT u.id, s.sesion_minutos INTO v_usuario, v_minutos
    FROM usuarios u
    JOIN tenant_seguridad s ON s.tenant_id = u.tenant_id
    JOIN tenants t ON t.id = u.tenant_id AND t.estado = 'activo'
   WHERE u.id = p_usuario_id AND u.tenant_id = p_tenant_id AND u.estado = 'activo'
     AND u.hash_clave IS NOT NULL
     AND (u.bloqueado_hasta IS NULL OR u.bloqueado_hasta <= UTC_TIMESTAMP(6))
     FOR UPDATE;
  IF v_usuario IS NULL THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'LOGIN_NO_PERMITIDO';
  END IF;

  SET v_mfa = EXISTS (SELECT 1 FROM usuario_mfa
                       WHERE usuario_id = p_usuario_id AND tenant_id = p_tenant_id AND confirmado = 1);
  IF v_mfa THEN
    SET v_minutos = 10;
  END IF;

  DELETE FROM sesiones
   WHERE usuario_id = p_usuario_id AND tenant_id = p_tenant_id AND expira_en <= UTC_TIMESTAMP(6);
  INSERT INTO sesiones (id_hash, tenant_id, usuario_id, mfa_verificado, ip, agente, expira_en)
  VALUES (p_id_hash, p_tenant_id, p_usuario_id, 0, COALESCE(p_ip, ''), LEFT(COALESCE(p_agente, ''), 255),
          UTC_TIMESTAMP(6) + INTERVAL v_minutos MINUTE);

  IF v_mfa THEN
    CALL sp_evento_seguridad_registrar(p_tenant_id, p_usuario_id, p_ip, p_solicitud, 'login_clave_correcta',
      'falta el código MFA');
  ELSE
    UPDATE usuarios SET intentos_fallidos = 0, ultimo_acceso_en = UTC_TIMESTAMP(6)
     WHERE id = p_usuario_id AND tenant_id = p_tenant_id;
    CALL sp_evento_seguridad_registrar(p_tenant_id, p_usuario_id, p_ip, p_solicitud, 'login_exitoso', '');
  END IF;
  COMMIT;

  SELECT v_mfa AS requiere_mfa;
END;
