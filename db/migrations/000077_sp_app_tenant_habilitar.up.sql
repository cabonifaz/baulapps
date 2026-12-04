DROP PROCEDURE IF EXISTS sp_app_tenant_habilitar;

-- Habilita una app para un tenant (por su código) o le quita la habilitación.
-- Solo desde el tenant de plataforma. Queda en la bitácora de la plataforma y del tenant.
CREATE PROCEDURE sp_app_tenant_habilitar(
  IN p_tenant_id BIGINT UNSIGNED,
  IN p_actor_id  BIGINT UNSIGNED,
  IN p_ip        VARCHAR(45),
  IN p_solicitud VARCHAR(32),
  IN p_app_id    BIGINT UNSIGNED,
  IN p_codigo    VARCHAR(64),
  IN p_habilitar TINYINT
)
BEGIN
  DECLARE v_objetivo  BIGINT UNSIGNED;
  DECLARE v_habilitar TINYINT DEFAULT (COALESCE(p_habilitar, 0) <> 0);
  DECLARE v_accion    VARCHAR(64);

  DECLARE EXIT HANDLER FOR SQLEXCEPTION
  BEGIN
    ROLLBACK;
    RESIGNAL;
  END;

  IF p_tenant_id IS NULL OR p_tenant_id <> 1 THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'NO_AUTORIZADO';
  END IF;
  SET v_accion = IF(v_habilitar, 'app.tenant.habilitar', 'app.tenant.quitar');

  START TRANSACTION;
  IF NOT EXISTS (SELECT 1 FROM apps WHERE id = p_app_id FOR UPDATE) THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'APP_NO_ENCONTRADA';
  END IF;
  SELECT id INTO v_objetivo
    FROM tenants
   WHERE codigo = CONVERT(LOWER(TRIM(COALESCE(p_codigo, ''))) USING ascii) COLLATE ascii_bin;
  IF v_objetivo IS NULL THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'TENANT_NO_ENCONTRADO';
  END IF;

  IF v_habilitar THEN
    INSERT INTO tenant_apps (tenant_id, app_id) VALUES (v_objetivo, p_app_id)
    ON DUPLICATE KEY UPDATE actualizado_en = actualizado_en;
  ELSE
    DELETE FROM tenant_apps WHERE tenant_id = v_objetivo AND app_id = p_app_id;
  END IF;

  CALL sp_auditoria_registrar(p_tenant_id, p_actor_id, p_ip, p_solicitud, v_accion, 'app', p_app_id,
    JSON_OBJECT('tenant_id', v_objetivo));
  IF v_objetivo <> p_tenant_id THEN
    CALL sp_auditoria_registrar(v_objetivo, NULL, p_ip, p_solicitud, v_accion, 'app', p_app_id,
      JSON_OBJECT('origen', 'plataforma'));
  END IF;
  COMMIT;
END;
