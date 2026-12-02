DROP PROCEDURE IF EXISTS sp_mfa_guardar_pendiente;

-- Guarda el secreto TOTP (ya cifrado por la aplicación) a la espera del primer código.
-- No reemplaza un MFA activo: para eso un administrador debe restablecerlo.
CREATE PROCEDURE sp_mfa_guardar_pendiente(
  IN p_tenant_id  BIGINT UNSIGNED,
  IN p_usuario_id BIGINT UNSIGNED,
  IN p_secreto    VARBINARY(255)
)
BEGIN
  DECLARE EXIT HANDLER FOR SQLEXCEPTION
  BEGIN
    ROLLBACK;
    RESIGNAL;
  END;

  IF p_secreto IS NULL OR LENGTH(p_secreto) NOT BETWEEN 29 AND 255 THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'MFA_SECRETO_INVALIDO';
  END IF;

  START TRANSACTION;
  IF NOT EXISTS (SELECT 1 FROM usuarios
                  WHERE id = p_usuario_id AND tenant_id = p_tenant_id AND estado = 'activo' FOR UPDATE) THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'USUARIO_NO_ENCONTRADO';
  END IF;
  IF EXISTS (SELECT 1 FROM usuario_mfa
              WHERE usuario_id = p_usuario_id AND tenant_id = p_tenant_id AND confirmado = 1) THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'MFA_YA_ACTIVO';
  END IF;

  DELETE FROM usuario_mfa WHERE usuario_id = p_usuario_id AND tenant_id = p_tenant_id;
  INSERT INTO usuario_mfa (tenant_id, usuario_id, secreto_cifrado) VALUES (p_tenant_id, p_usuario_id, p_secreto);
  COMMIT;
END;
