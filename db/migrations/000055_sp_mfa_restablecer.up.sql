DROP PROCEDURE IF EXISTS sp_mfa_restablecer;

-- Un administrador quita el MFA de un usuario del tenant (p. ej. perdió el teléfono).
-- Cierra sus sesiones; el usuario lo configura de nuevo al ingresar.
CREATE PROCEDURE sp_mfa_restablecer(
  IN p_tenant_id  BIGINT UNSIGNED,
  IN p_actor_id   BIGINT UNSIGNED,
  IN p_ip         VARCHAR(45),
  IN p_solicitud  VARCHAR(32),
  IN p_usuario_id BIGINT UNSIGNED
)
BEGIN
  DECLARE EXIT HANDLER FOR SQLEXCEPTION
  BEGIN
    ROLLBACK;
    RESIGNAL;
  END;

  START TRANSACTION;
  IF NOT EXISTS (SELECT 1 FROM usuarios WHERE id = p_usuario_id AND tenant_id = p_tenant_id FOR UPDATE) THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'USUARIO_NO_ENCONTRADO';
  END IF;
  IF EXISTS (SELECT 1 FROM usuarios WHERE id = p_usuario_id AND tenant_id = p_tenant_id AND rol = 'super_admin')
     AND NOT EXISTS (SELECT 1 FROM usuarios
                      WHERE id = p_actor_id AND tenant_id = p_tenant_id AND rol = 'super_admin' AND estado = 'activo') THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'NO_AUTORIZADO';
  END IF;

  DELETE FROM usuario_mfa WHERE usuario_id = p_usuario_id AND tenant_id = p_tenant_id;
  DELETE FROM sesiones WHERE usuario_id = p_usuario_id AND tenant_id = p_tenant_id;
  CALL sp_evento_seguridad_registrar(p_tenant_id, p_usuario_id, p_ip, p_solicitud, 'mfa_restablecido', '');
  CALL sp_auditoria_registrar(p_tenant_id, p_actor_id, p_ip, p_solicitud, 'usuario.mfa.restablecer',
    'usuario', p_usuario_id, JSON_OBJECT());
  COMMIT;
END;
