DROP PROCEDURE IF EXISTS sp_app_registrar_prueba;

-- Registra el resultado de "Probar conexión". Una prueba exitosa habilita la activación.
-- Solo desde el tenant de plataforma.
CREATE PROCEDURE sp_app_registrar_prueba(
  IN p_tenant_id BIGINT UNSIGNED,
  IN p_actor_id  BIGINT UNSIGNED,
  IN p_ip        VARCHAR(45),
  IN p_solicitud VARCHAR(32),
  IN p_app_id    BIGINT UNSIGNED,
  IN p_exitosa   TINYINT,
  IN p_detalle   VARCHAR(255)
)
BEGIN
  DECLARE v_exitosa TINYINT DEFAULT (COALESCE(p_exitosa, 0) <> 0);

  DECLARE EXIT HANDLER FOR SQLEXCEPTION
  BEGIN
    ROLLBACK;
    RESIGNAL;
  END;

  IF p_tenant_id IS NULL OR p_tenant_id <> 1 THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'NO_AUTORIZADO';
  END IF;

  START TRANSACTION;
  IF NOT EXISTS (SELECT 1 FROM apps WHERE id = p_app_id FOR UPDATE) THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'APP_NO_ENCONTRADA';
  END IF;
  IF v_exitosa THEN
    UPDATE apps SET probada_en = UTC_TIMESTAMP(6), actualizado_en = UTC_TIMESTAMP(6) WHERE id = p_app_id;
  END IF;
  CALL sp_auditoria_registrar(p_tenant_id, p_actor_id, p_ip, p_solicitud, 'app.probar', 'app', p_app_id,
    JSON_OBJECT('exitosa', v_exitosa, 'detalle', COALESCE(p_detalle, '')));
  COMMIT;
END;
