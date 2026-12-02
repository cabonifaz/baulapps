DROP PROCEDURE IF EXISTS sp_codigo_acceso_crear;

-- Genera (o reemplaza) el código de acceso de un usuario del tenant. La aplicación crea el
-- código al azar y aquí solo llega su sha256.
CREATE PROCEDURE sp_codigo_acceso_crear(
  IN p_tenant_id   BIGINT UNSIGNED,
  IN p_actor_id    BIGINT UNSIGNED,
  IN p_ip          VARCHAR(45),
  IN p_solicitud   VARCHAR(32),
  IN p_usuario_id  BIGINT UNSIGNED,
  IN p_codigo_hash VARCHAR(64),
  IN p_minutos     INT
)
BEGIN
  DECLARE EXIT HANDLER FOR SQLEXCEPTION
  BEGIN
    ROLLBACK;
    RESIGNAL;
  END;

  IF NOT REGEXP_LIKE(COALESCE(p_codigo_hash, ''), '^[0-9a-f]{64}$', 'c') THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'CODIGO_ACCESO_INVALIDO';
  END IF;
  IF COALESCE(p_minutos, 0) NOT BETWEEN 5 AND 4320 THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'CODIGO_ACCESO_VIGENCIA_INVALIDA';
  END IF;

  START TRANSACTION;
  IF NOT EXISTS (SELECT 1 FROM usuarios
                  WHERE id = p_usuario_id AND tenant_id = p_tenant_id AND estado = 'activo' FOR UPDATE) THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'USUARIO_NO_ENCONTRADO';
  END IF;
  -- El código permite definir la contraseña: el de un super administrador solo lo genera otro.
  IF EXISTS (SELECT 1 FROM usuarios WHERE id = p_usuario_id AND tenant_id = p_tenant_id AND rol = 'super_admin')
     AND NOT EXISTS (SELECT 1 FROM usuarios
                      WHERE id = p_actor_id AND tenant_id = p_tenant_id AND rol = 'super_admin' AND estado = 'activo') THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'NO_AUTORIZADO';
  END IF;

  DELETE FROM codigos_acceso WHERE usuario_id = p_usuario_id AND tenant_id = p_tenant_id;
  INSERT INTO codigos_acceso (usuario_id, tenant_id, codigo_hash, expira_en)
  VALUES (p_usuario_id, p_tenant_id, p_codigo_hash, UTC_TIMESTAMP(6) + INTERVAL p_minutos MINUTE);

  CALL sp_evento_seguridad_registrar(p_tenant_id, p_usuario_id, p_ip, p_solicitud, 'codigo_acceso_generado', '');
  CALL sp_auditoria_registrar(p_tenant_id, p_actor_id, p_ip, p_solicitud, 'usuario.codigo_acceso.crear',
    'usuario', p_usuario_id, JSON_OBJECT('minutos', p_minutos));
  COMMIT;
END;
