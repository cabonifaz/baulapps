DROP PROCEDURE IF EXISTS sp_evento_seguridad_registrar;

-- Registra un evento de seguridad del tenant (login, fallos, MFA, 403, cambios de rol...).
CREATE PROCEDURE sp_evento_seguridad_registrar(
  IN p_tenant_id  BIGINT UNSIGNED,
  IN p_usuario_id BIGINT UNSIGNED,
  IN p_ip         VARCHAR(45),
  IN p_solicitud  VARCHAR(32),
  IN p_evento     VARCHAR(64),
  IN p_detalle    VARCHAR(255)
)
BEGIN
  INSERT INTO eventos_seguridad (tenant_id, usuario_id, evento, detalle, ip, solicitud)
  VALUES (p_tenant_id, p_usuario_id, p_evento, COALESCE(p_detalle, ''), COALESCE(p_ip, ''), COALESCE(p_solicitud, ''));
END;
