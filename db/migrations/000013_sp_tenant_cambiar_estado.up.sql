DROP PROCEDURE IF EXISTS sp_tenant_cambiar_estado;

-- Suspende o reactiva un tenant. Solo desde el tenant de plataforma, que no puede suspenderse.
CREATE PROCEDURE sp_tenant_cambiar_estado(
  IN p_tenant_id   BIGINT UNSIGNED,
  IN p_actor_id    BIGINT UNSIGNED,
  IN p_ip          VARCHAR(45),
  IN p_solicitud   VARCHAR(32),
  IN p_objetivo_id BIGINT UNSIGNED,
  IN p_estado      VARCHAR(16)
)
BEGIN
  DECLARE v_anterior VARCHAR(16);

  DECLARE EXIT HANDLER FOR SQLEXCEPTION
  BEGIN
    ROLLBACK;
    RESIGNAL;
  END;

  IF p_tenant_id IS NULL OR p_tenant_id <> 1 THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'NO_AUTORIZADO';
  END IF;
  IF p_estado IS NULL OR p_estado NOT IN ('activo', 'suspendido') THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'TENANT_ESTADO_INVALIDO';
  END IF;
  IF p_objetivo_id = 1 THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'TENANT_PLATAFORMA_PROTEGIDO';
  END IF;

  START TRANSACTION;
  SELECT estado INTO v_anterior FROM tenants WHERE id = p_objetivo_id FOR UPDATE;
  IF v_anterior IS NULL THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'TENANT_NO_ENCONTRADO';
  END IF;

  UPDATE tenants SET estado = p_estado, actualizado_en = UTC_TIMESTAMP(6) WHERE id = p_objetivo_id;
  CALL sp_auditoria_registrar(p_tenant_id, p_actor_id, p_ip, p_solicitud, 'tenant.cambiar_estado', 'tenant',
    p_objetivo_id, JSON_OBJECT('antes', v_anterior, 'despues', p_estado));
  COMMIT;
END;
