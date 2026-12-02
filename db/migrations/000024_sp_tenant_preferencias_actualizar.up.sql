DROP PROCEDURE IF EXISTS sp_tenant_preferencias_actualizar;

-- Actualiza zona horaria e idioma del tenant. La aplicación valida que la zona horaria exista.
CREATE PROCEDURE sp_tenant_preferencias_actualizar(
  IN p_tenant_id    BIGINT UNSIGNED,
  IN p_actor_id     BIGINT UNSIGNED,
  IN p_ip           VARCHAR(45),
  IN p_solicitud    VARCHAR(32),
  IN p_zona_horaria VARCHAR(128),
  IN p_idioma       VARCHAR(16)
)
BEGIN
  DECLARE v_zona  VARCHAR(128) DEFAULT TRIM(COALESCE(p_zona_horaria, ''));
  DECLARE v_antes JSON;

  DECLARE EXIT HANDLER FOR SQLEXCEPTION
  BEGIN
    ROLLBACK;
    RESIGNAL;
  END;

  IF NOT REGEXP_LIKE(v_zona, '^[A-Za-z0-9_+/-]{1,64}$') THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'PREFERENCIAS_ZONA_INVALIDA';
  END IF;
  IF p_idioma IS NULL OR p_idioma NOT IN ('es', 'en') THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'PREFERENCIAS_IDIOMA_INVALIDO';
  END IF;

  START TRANSACTION;
  SELECT JSON_OBJECT('zona_horaria', zona_horaria, 'idioma', idioma) INTO v_antes
    FROM tenant_preferencias WHERE tenant_id = p_tenant_id FOR UPDATE;
  IF v_antes IS NULL THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'TENANT_NO_ENCONTRADO';
  END IF;

  UPDATE tenant_preferencias
     SET zona_horaria = v_zona, idioma = p_idioma, actualizado_en = UTC_TIMESTAMP(6)
   WHERE tenant_id = p_tenant_id;
  CALL sp_auditoria_registrar(p_tenant_id, p_actor_id, p_ip, p_solicitud, 'preferencias.actualizar',
    'preferencias', p_tenant_id, JSON_OBJECT('antes', v_antes,
      'despues', JSON_OBJECT('zona_horaria', v_zona, 'idioma', p_idioma)));
  COMMIT;
END;
