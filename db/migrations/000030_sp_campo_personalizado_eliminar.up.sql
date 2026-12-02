DROP PROCEDURE IF EXISTS sp_campo_personalizado_eliminar;

-- Elimina un campo personalizado del tenant.
CREATE PROCEDURE sp_campo_personalizado_eliminar(
  IN p_tenant_id BIGINT UNSIGNED,
  IN p_actor_id  BIGINT UNSIGNED,
  IN p_ip        VARCHAR(45),
  IN p_solicitud VARCHAR(32),
  IN p_id        BIGINT UNSIGNED
)
BEGIN
  DECLARE v_antes JSON;

  DECLARE EXIT HANDLER FOR SQLEXCEPTION
  BEGIN
    ROLLBACK;
    RESIGNAL;
  END;

  START TRANSACTION;
  SELECT JSON_OBJECT('clave', clave, 'etiqueta', etiqueta, 'tipo', tipo) INTO v_antes
    FROM campos_personalizados
   WHERE id = p_id AND tenant_id = p_tenant_id FOR UPDATE;
  IF v_antes IS NULL THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'CAMPO_NO_ENCONTRADO';
  END IF;

  DELETE FROM campos_personalizados WHERE id = p_id AND tenant_id = p_tenant_id;
  CALL sp_auditoria_registrar(p_tenant_id, p_actor_id, p_ip, p_solicitud, 'campo.eliminar', 'campo', p_id, v_antes);
  COMMIT;
END;
