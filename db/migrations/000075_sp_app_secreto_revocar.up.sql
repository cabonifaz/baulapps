DROP PROCEDURE IF EXISTS sp_app_secreto_revocar;

-- Revoca un secreto de inmediato, sin periodo de gracia. Solo desde el tenant de plataforma.
CREATE PROCEDURE sp_app_secreto_revocar(
  IN p_tenant_id  BIGINT UNSIGNED,
  IN p_actor_id   BIGINT UNSIGNED,
  IN p_ip         VARCHAR(45),
  IN p_solicitud  VARCHAR(32),
  IN p_app_id     BIGINT UNSIGNED,
  IN p_secreto_id BIGINT UNSIGNED
)
BEGIN
  DECLARE EXIT HANDLER FOR SQLEXCEPTION
  BEGIN
    ROLLBACK;
    RESIGNAL;
  END;

  IF p_tenant_id IS NULL OR p_tenant_id <> 1 THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'NO_AUTORIZADO';
  END IF;

  START TRANSACTION;
  UPDATE app_secretos
     SET revocado_en = UTC_TIMESTAMP(6)
   WHERE id = p_secreto_id AND app_id = p_app_id AND revocado_en IS NULL;
  IF ROW_COUNT() = 0 THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'APP_SECRETO_NO_ENCONTRADO';
  END IF;

  CALL sp_auditoria_registrar(p_tenant_id, p_actor_id, p_ip, p_solicitud, 'app.secreto.revocar', 'app', p_app_id,
    JSON_OBJECT('secreto_id', p_secreto_id));
  CALL sp_evento_seguridad_registrar(p_tenant_id, p_actor_id, p_ip, p_solicitud, 'app_secreto_revocado',
    CONCAT('app ', p_app_id));
  COMMIT;
END;
