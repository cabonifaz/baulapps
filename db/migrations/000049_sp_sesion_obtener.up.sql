DROP PROCEDURE IF EXISTS sp_sesion_obtener;

-- Devuelve la sesión vigente de este tenant con los datos del usuario: cero o una fila.
-- Una sesión de otro tenant, vencida o de un usuario inactivo no devuelve nada.
CREATE PROCEDURE sp_sesion_obtener(
  IN p_tenant_id BIGINT UNSIGNED,
  IN p_id_hash   VARCHAR(64)
)
BEGIN
  SELECT u.id, u.correo, u.nombre, u.rol, s.mfa_verificado,
         EXISTS (SELECT 1 FROM usuario_mfa m
                  WHERE m.usuario_id = u.id AND m.tenant_id = u.tenant_id AND m.confirmado = 1) AS mfa_activo,
         ts.mfa_obligatorio
    FROM sesiones s
    JOIN usuarios u ON u.id = s.usuario_id AND u.tenant_id = s.tenant_id
    JOIN tenant_seguridad ts ON ts.tenant_id = s.tenant_id
   WHERE s.id_hash = CONVERT(COALESCE(p_id_hash, '') USING ascii) COLLATE ascii_bin
     AND s.tenant_id = p_tenant_id
     AND s.expira_en > UTC_TIMESTAMP(6)
     AND u.estado = 'activo';
END;
