DROP PROCEDURE IF EXISTS sp_usuario_obtener;

-- Devuelve un usuario del tenant con sus campos personalizados como objeto JSON: cero o una fila.
CREATE PROCEDURE sp_usuario_obtener(
  IN p_tenant_id BIGINT UNSIGNED,
  IN p_id        BIGINT UNSIGNED
)
BEGIN
  SELECT u.id, u.correo, u.nombre, u.rol, u.estado,
         (u.bloqueado_hasta IS NOT NULL AND u.bloqueado_hasta > UTC_TIMESTAMP(6)) AS bloqueado,
         (u.hash_clave IS NOT NULL) AS tiene_clave,
         EXISTS (SELECT 1 FROM usuario_mfa m WHERE m.usuario_id = u.id AND m.confirmado = 1) AS mfa_activo,
         CAST(COALESCE((SELECT JSON_OBJECTAGG(c.clave, uc.valor)
                          FROM usuario_campos uc
                          JOIN campos_personalizados c ON c.id = uc.campo_id AND c.tenant_id = uc.tenant_id
                         WHERE uc.usuario_id = u.id AND uc.tenant_id = u.tenant_id), JSON_OBJECT()) AS CHAR) AS campos
    FROM usuarios u
   WHERE u.id = p_id
     AND u.tenant_id = p_tenant_id;
END;
