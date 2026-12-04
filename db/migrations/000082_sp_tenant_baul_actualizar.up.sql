DROP PROCEDURE IF EXISTS sp_tenant_baul_actualizar;

-- Define si el baúl del tenant oculta las apps donde la persona no tiene acceso.
CREATE PROCEDURE sp_tenant_baul_actualizar(
  IN p_tenant_id BIGINT UNSIGNED,
  IN p_actor_id  BIGINT UNSIGNED,
  IN p_ip        VARCHAR(45),
  IN p_solicitud VARCHAR(32),
  IN p_ocultar   TINYINT
)
BEGIN
  DECLARE v_ocultar TINYINT DEFAULT (COALESCE(p_ocultar, 0) <> 0);

  DECLARE EXIT HANDLER FOR SQLEXCEPTION
  BEGIN
    ROLLBACK;
    RESIGNAL;
  END;

  START TRANSACTION;
  IF NOT EXISTS (SELECT 1 FROM tenant_preferencias WHERE tenant_id = p_tenant_id FOR UPDATE) THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'TENANT_NO_ENCONTRADO';
  END IF;
  UPDATE tenant_preferencias
     SET ocultar_apps_sin_acceso = v_ocultar, actualizado_en = UTC_TIMESTAMP(6)
   WHERE tenant_id = p_tenant_id;
  CALL sp_auditoria_registrar(p_tenant_id, p_actor_id, p_ip, p_solicitud, 'baul.preferencias', 'tenant', p_tenant_id,
    JSON_OBJECT('ocultar_apps_sin_acceso', v_ocultar));
  COMMIT;
END;
