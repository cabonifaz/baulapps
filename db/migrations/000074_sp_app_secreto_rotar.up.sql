DROP PROCEDURE IF EXISTS sp_app_secreto_rotar;

-- Emite un secreto nuevo para una app confidencial. Los secretos vigentes siguen
-- funcionando durante el periodo de gracia (0 a 168 horas) y luego vencen.
-- Solo desde el tenant de plataforma.
CREATE PROCEDURE sp_app_secreto_rotar(
  IN p_tenant_id     BIGINT UNSIGNED,
  IN p_actor_id      BIGINT UNSIGNED,
  IN p_ip            VARCHAR(45),
  IN p_solicitud     VARCHAR(32),
  IN p_app_id        BIGINT UNSIGNED,
  IN p_secreto_hash  VARCHAR(64),
  IN p_gracia_horas  INT
)
BEGIN
  DECLARE v_tipo   VARCHAR(16);
  DECLARE v_ahora  DATETIME(6) DEFAULT UTC_TIMESTAMP(6);
  DECLARE v_limite DATETIME(6);

  DECLARE EXIT HANDLER FOR SQLEXCEPTION
  BEGIN
    ROLLBACK;
    RESIGNAL;
  END;

  IF p_tenant_id IS NULL OR p_tenant_id <> 1 THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'NO_AUTORIZADO';
  END IF;
  IF NOT REGEXP_LIKE(COALESCE(p_secreto_hash, ''), '^[0-9a-f]{64}$', 'c') THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'APP_SECRETO_INVALIDO';
  END IF;
  IF p_gracia_horas IS NULL OR p_gracia_horas NOT BETWEEN 0 AND 168 THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'APP_GRACIA_INVALIDA';
  END IF;
  SET v_limite = v_ahora + INTERVAL p_gracia_horas HOUR;

  START TRANSACTION;
  SELECT tipo INTO v_tipo FROM apps WHERE id = p_app_id FOR UPDATE;
  IF v_tipo IS NULL THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'APP_NO_ENCONTRADA';
  END IF;
  IF v_tipo <> 'confidencial' THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'APP_ES_PUBLICA';
  END IF;

  UPDATE app_secretos
     SET expira_en = v_limite
   WHERE app_id = p_app_id AND revocado_en IS NULL AND (expira_en IS NULL OR expira_en > v_limite);
  INSERT INTO app_secretos (app_id, hash) VALUES (p_app_id, p_secreto_hash);

  CALL sp_auditoria_registrar(p_tenant_id, p_actor_id, p_ip, p_solicitud, 'app.secreto.rotar', 'app', p_app_id,
    JSON_OBJECT('secreto_id', LAST_INSERT_ID(), 'gracia_horas', p_gracia_horas));
  CALL sp_evento_seguridad_registrar(p_tenant_id, p_actor_id, p_ip, p_solicitud, 'app_secreto_rotado',
    CONCAT('app ', p_app_id));
  COMMIT;
END;
