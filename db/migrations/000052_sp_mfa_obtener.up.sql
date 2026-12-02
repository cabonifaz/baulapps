DROP PROCEDURE IF EXISTS sp_mfa_obtener;

-- Devuelve el MFA de un usuario del tenant: cero o una fila. El secreto viaja cifrado
-- (AES-GCM); solo la aplicación tiene la llave.
CREATE PROCEDURE sp_mfa_obtener(
  IN p_tenant_id  BIGINT UNSIGNED,
  IN p_usuario_id BIGINT UNSIGNED
)
BEGIN
  SELECT m.secreto_cifrado, m.confirmado, m.ultimo_paso
    FROM usuario_mfa m
   WHERE m.usuario_id = p_usuario_id
     AND m.tenant_id = p_tenant_id;
END;
