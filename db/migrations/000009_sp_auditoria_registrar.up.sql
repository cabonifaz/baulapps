DROP PROCEDURE IF EXISTS sp_auditoria_registrar;

-- Registra un cambio en la bitácora del tenant. Lo llaman los demás SP dentro de su transacción.
CREATE PROCEDURE sp_auditoria_registrar(
  IN p_tenant_id  BIGINT UNSIGNED,
  IN p_actor_id   BIGINT UNSIGNED,
  IN p_ip         VARCHAR(45),
  IN p_solicitud  VARCHAR(32),
  IN p_accion     VARCHAR(64),
  IN p_entidad    VARCHAR(64),
  IN p_entidad_id VARCHAR(64),
  IN p_detalle    JSON
)
BEGIN
  INSERT INTO auditoria (tenant_id, actor_id, accion, entidad, entidad_id, detalle, ip, solicitud)
  VALUES (p_tenant_id, p_actor_id, p_accion, p_entidad, COALESCE(p_entidad_id, ''), p_detalle,
          COALESCE(p_ip, ''), COALESCE(p_solicitud, ''));
END;
