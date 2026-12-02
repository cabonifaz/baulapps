DROP PROCEDURE IF EXISTS sp_campo_personalizado_actualizar;

-- Actualiza un campo personalizado del tenant. La clave y el tipo no cambian.
CREATE PROCEDURE sp_campo_personalizado_actualizar(
  IN p_tenant_id   BIGINT UNSIGNED,
  IN p_actor_id    BIGINT UNSIGNED,
  IN p_ip          VARCHAR(45),
  IN p_solicitud   VARCHAR(32),
  IN p_id          BIGINT UNSIGNED,
  IN p_etiqueta    VARCHAR(255),
  IN p_opciones    JSON,
  IN p_obligatorio TINYINT,
  IN p_orden       INT,
  IN p_activo      TINYINT
)
BEGIN
  DECLARE v_etiqueta    VARCHAR(255) DEFAULT TRIM(COALESCE(p_etiqueta, ''));
  DECLARE v_obligatorio TINYINT DEFAULT (COALESCE(p_obligatorio, 0) <> 0);
  DECLARE v_activo      TINYINT DEFAULT (COALESCE(p_activo, 0) <> 0);
  DECLARE v_orden       INT DEFAULT COALESCE(p_orden, 0);
  DECLARE v_tipo        VARCHAR(16);
  DECLARE v_antes       JSON;
  DECLARE v_opciones    JSON DEFAULT NULL;

  DECLARE EXIT HANDLER FOR SQLEXCEPTION
  BEGIN
    ROLLBACK;
    RESIGNAL;
  END;

  IF CHAR_LENGTH(v_etiqueta) NOT BETWEEN 1 AND 80 THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'CAMPO_ETIQUETA_INVALIDA';
  END IF;
  IF v_orden NOT BETWEEN 0 AND 1000 THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'CAMPO_ORDEN_INVALIDO';
  END IF;

  START TRANSACTION;
  SELECT tipo, JSON_OBJECT('etiqueta', etiqueta, 'opciones', opciones, 'obligatorio', obligatorio,
                           'orden', orden, 'activo', activo)
    INTO v_tipo, v_antes
    FROM campos_personalizados
   WHERE id = p_id AND tenant_id = p_tenant_id FOR UPDATE;
  IF v_tipo IS NULL THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'CAMPO_NO_ENCONTRADO';
  END IF;
  IF v_tipo = 'lista' THEN
    IF p_opciones IS NULL OR JSON_TYPE(p_opciones) <> 'ARRAY'
       OR JSON_LENGTH(p_opciones) NOT BETWEEN 1 AND 50 THEN
      SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'CAMPO_OPCIONES_INVALIDAS';
    END IF;
    SET v_opciones = p_opciones;
  END IF;

  UPDATE campos_personalizados
     SET etiqueta = v_etiqueta, opciones = v_opciones, obligatorio = v_obligatorio, orden = v_orden,
         activo = v_activo, actualizado_en = UTC_TIMESTAMP(6)
   WHERE id = p_id AND tenant_id = p_tenant_id;
  CALL sp_auditoria_registrar(p_tenant_id, p_actor_id, p_ip, p_solicitud, 'campo.actualizar', 'campo', p_id,
    JSON_OBJECT('antes', v_antes, 'despues', JSON_OBJECT('etiqueta', v_etiqueta, 'opciones', v_opciones,
      'obligatorio', v_obligatorio, 'orden', v_orden, 'activo', v_activo)));
  COMMIT;
END;
