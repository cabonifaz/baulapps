DROP PROCEDURE IF EXISTS sp_usuario_cambiar_clave;

-- Guarda la nueva contraseña (hash argon2id calculado por la aplicación, que ya verificó
-- la contraseña actual) y cierra las demás sesiones del usuario.
CREATE PROCEDURE sp_usuario_cambiar_clave(
  IN p_tenant_id         BIGINT UNSIGNED,
  IN p_usuario_id        BIGINT UNSIGNED,
  IN p_ip                VARCHAR(45),
  IN p_solicitud         VARCHAR(32),
  IN p_hash_clave        VARCHAR(255),
  IN p_id_hash_conservar VARCHAR(64)
)
BEGIN
  DECLARE v_conservar VARCHAR(64) CHARACTER SET ascii COLLATE ascii_bin
                      DEFAULT CONVERT(COALESCE(p_id_hash_conservar, '') USING ascii);

  DECLARE EXIT HANDLER FOR SQLEXCEPTION
  BEGIN
    ROLLBACK;
    RESIGNAL;
  END;

  IF COALESCE(p_hash_clave, '') NOT LIKE '$argon2id$%' THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'CLAVE_HASH_INVALIDO';
  END IF;

  START TRANSACTION;
  IF NOT EXISTS (SELECT 1 FROM usuarios
                  WHERE id = p_usuario_id AND tenant_id = p_tenant_id AND estado = 'activo' FOR UPDATE) THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'USUARIO_NO_ENCONTRADO';
  END IF;

  UPDATE usuarios
     SET hash_clave = p_hash_clave, clave_actualizada_en = UTC_TIMESTAMP(6), actualizado_en = UTC_TIMESTAMP(6)
   WHERE id = p_usuario_id AND tenant_id = p_tenant_id;
  DELETE FROM sesiones
   WHERE usuario_id = p_usuario_id AND tenant_id = p_tenant_id AND id_hash <> v_conservar;
  DELETE FROM codigos_acceso WHERE usuario_id = p_usuario_id AND tenant_id = p_tenant_id;
  CALL sp_evento_seguridad_registrar(p_tenant_id, p_usuario_id, p_ip, p_solicitud, 'clave_cambiada', '');
  COMMIT;
END;
