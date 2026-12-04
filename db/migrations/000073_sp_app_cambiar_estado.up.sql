DROP PROCEDURE IF EXISTS sp_app_cambiar_estado;

-- Activa o desactiva una app. Para activarla debe haber pasado "Probar conexión" y, si es
-- confidencial, tener un secreto vigente. Desactivar es inmediato.
-- Solo desde el tenant de plataforma.
CREATE PROCEDURE sp_app_cambiar_estado(
  IN p_tenant_id BIGINT UNSIGNED,
  IN p_actor_id  BIGINT UNSIGNED,
  IN p_ip        VARCHAR(45),
  IN p_solicitud VARCHAR(32),
  IN p_app_id    BIGINT UNSIGNED,
  IN p_estado    VARCHAR(16)
)
BEGIN
  DECLARE v_anterior VARCHAR(16);
  DECLARE v_tipo     VARCHAR(16);
  DECLARE v_probada  DATETIME(6);

  DECLARE EXIT HANDLER FOR SQLEXCEPTION
  BEGIN
    ROLLBACK;
    RESIGNAL;
  END;

  IF p_tenant_id IS NULL OR p_tenant_id <> 1 THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'NO_AUTORIZADO';
  END IF;
  IF p_estado IS NULL OR p_estado NOT IN ('activa', 'inactiva') THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'APP_ESTADO_INVALIDO';
  END IF;

  START TRANSACTION;
  SELECT estado, tipo, probada_en INTO v_anterior, v_tipo, v_probada FROM apps WHERE id = p_app_id FOR UPDATE;
  IF v_anterior IS NULL THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'APP_NO_ENCONTRADA';
  END IF;
  IF p_estado = 'activa' THEN
    IF v_probada IS NULL THEN
      SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'APP_SIN_PROBAR';
    END IF;
    IF v_tipo = 'confidencial' AND NOT EXISTS (
         SELECT 1 FROM app_secretos
          WHERE app_id = p_app_id AND revocado_en IS NULL
            AND (expira_en IS NULL OR expira_en > UTC_TIMESTAMP(6))) THEN
      SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'APP_SIN_SECRETO';
    END IF;
  END IF;

  UPDATE apps SET estado = p_estado, actualizado_en = UTC_TIMESTAMP(6) WHERE id = p_app_id;
  CALL sp_auditoria_registrar(p_tenant_id, p_actor_id, p_ip, p_solicitud, 'app.cambiar_estado', 'app', p_app_id,
    JSON_OBJECT('antes', v_anterior, 'despues', p_estado));
  CALL sp_evento_seguridad_registrar(p_tenant_id, p_actor_id, p_ip, p_solicitud,
    IF(p_estado = 'activa', 'app_activada', 'app_desactivada'), CONCAT('app ', p_app_id));
  COMMIT;
END;
