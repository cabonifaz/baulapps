DROP PROCEDURE IF EXISTS sp_tenant_app_actualizar;

-- El administrador del tenant decide si una app habilitada se ve en su baúl, en qué
-- orden y con qué nombre.
CREATE PROCEDURE sp_tenant_app_actualizar(
  IN p_tenant_id      BIGINT UNSIGNED,
  IN p_actor_id       BIGINT UNSIGNED,
  IN p_ip             VARCHAR(45),
  IN p_solicitud      VARCHAR(32),
  IN p_app_id         BIGINT UNSIGNED,
  IN p_visible        TINYINT,
  IN p_orden          INT,
  IN p_nombre_visible VARCHAR(255)
)
BEGIN
  DECLARE v_visible TINYINT DEFAULT (COALESCE(p_visible, 0) <> 0);
  DECLARE v_orden   INT DEFAULT COALESCE(p_orden, 0);
  DECLARE v_nombre  VARCHAR(255) DEFAULT TRIM(COALESCE(p_nombre_visible, ''));

  DECLARE EXIT HANDLER FOR SQLEXCEPTION
  BEGIN
    ROLLBACK;
    RESIGNAL;
  END;

  IF v_orden NOT BETWEEN 0 AND 1000 THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'APP_ORDEN_INVALIDO';
  END IF;
  IF CHAR_LENGTH(v_nombre) > 80 THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'APP_NOMBRE_VISIBLE_INVALIDO';
  END IF;

  START TRANSACTION;
  IF NOT EXISTS (SELECT 1 FROM tenant_apps WHERE tenant_id = p_tenant_id AND app_id = p_app_id FOR UPDATE) THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'APP_NO_HABILITADA';
  END IF;

  UPDATE tenant_apps
     SET visible = v_visible, orden = v_orden, nombre_visible = v_nombre, actualizado_en = UTC_TIMESTAMP(6)
   WHERE tenant_id = p_tenant_id AND app_id = p_app_id;
  CALL sp_auditoria_registrar(p_tenant_id, p_actor_id, p_ip, p_solicitud, 'app.presentacion', 'app', p_app_id,
    JSON_OBJECT('visible', v_visible, 'orden', v_orden, 'nombre_visible', v_nombre));
  COMMIT;
END;
