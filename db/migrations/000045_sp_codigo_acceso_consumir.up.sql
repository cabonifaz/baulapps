DROP PROCEDURE IF EXISTS sp_codigo_acceso_consumir;

-- Canjea un código de acceso: define la contraseña (ya convertida a hash argon2id por la
-- aplicación), desbloquea la cuenta y cierra todas sus sesiones. El código vale una sola
-- vez y se anula tras 5 intentos fallidos. Todos los fallos responden lo mismo para no
-- revelar si el correo existe.
CREATE PROCEDURE sp_codigo_acceso_consumir(
  IN p_tenant_id   BIGINT UNSIGNED,
  IN p_ip          VARCHAR(45),
  IN p_solicitud   VARCHAR(32),
  IN p_correo      VARCHAR(512),
  IN p_codigo_hash VARCHAR(64),
  IN p_hash_clave  VARCHAR(255)
)
BEGIN
  DECLARE v_correo     VARCHAR(512) DEFAULT LOWER(TRIM(COALESCE(p_correo, '')));
  DECLARE v_usuario_id BIGINT UNSIGNED;
  DECLARE v_hash       CHAR(64);

  DECLARE EXIT HANDLER FOR SQLEXCEPTION
  BEGIN
    ROLLBACK;
    RESIGNAL;
  END;

  IF COALESCE(p_hash_clave, '') NOT LIKE '$argon2id$%' THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'CLAVE_HASH_INVALIDO';
  END IF;

  SELECT u.id, c.codigo_hash INTO v_usuario_id, v_hash
    FROM usuarios u
    LEFT JOIN codigos_acceso c
           ON c.usuario_id = u.id AND c.tenant_id = u.tenant_id
          AND c.expira_en > UTC_TIMESTAMP(6) AND c.intentos < 5
   WHERE u.tenant_id = p_tenant_id AND u.correo = v_correo AND u.estado = 'activo';

  IF v_usuario_id IS NULL OR v_hash IS NULL OR v_hash <> COALESCE(p_codigo_hash, '') THEN
    -- Sin transacción abierta: el intento y el evento quedan registrados aunque se rechace.
    UPDATE codigos_acceso SET intentos = intentos + 1
     WHERE usuario_id = v_usuario_id AND tenant_id = p_tenant_id;
    CALL sp_evento_seguridad_registrar(p_tenant_id, v_usuario_id, p_ip, p_solicitud, 'codigo_acceso_fallido', '');
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'CODIGO_ACCESO_INVALIDO';
  END IF;

  START TRANSACTION;
  UPDATE usuarios
     SET hash_clave = p_hash_clave, clave_actualizada_en = UTC_TIMESTAMP(6),
         intentos_fallidos = 0, bloqueado_hasta = NULL, actualizado_en = UTC_TIMESTAMP(6)
   WHERE id = v_usuario_id AND tenant_id = p_tenant_id;
  DELETE FROM codigos_acceso WHERE usuario_id = v_usuario_id AND tenant_id = p_tenant_id;
  DELETE FROM sesiones WHERE usuario_id = v_usuario_id AND tenant_id = p_tenant_id;
  CALL sp_evento_seguridad_registrar(p_tenant_id, v_usuario_id, p_ip, p_solicitud, 'clave_definida_con_codigo', '');
  COMMIT;
END;
