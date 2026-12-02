DROP PROCEDURE IF EXISTS sp_campo_personalizado_crear;

-- Crea un campo personalizado para los usuarios del tenant.
CREATE PROCEDURE sp_campo_personalizado_crear(
  IN  p_tenant_id   BIGINT UNSIGNED,
  IN  p_actor_id    BIGINT UNSIGNED,
  IN  p_ip          VARCHAR(45),
  IN  p_solicitud   VARCHAR(32),
  IN  p_clave       VARCHAR(80),
  IN  p_etiqueta    VARCHAR(255),
  IN  p_tipo        VARCHAR(16),
  IN  p_opciones    JSON,
  IN  p_obligatorio TINYINT,
  IN  p_orden       INT,
  OUT p_id          BIGINT UNSIGNED
)
BEGIN
  DECLARE v_clave       VARCHAR(80) DEFAULT TRIM(COALESCE(p_clave, ''));
  DECLARE v_etiqueta    VARCHAR(255) DEFAULT TRIM(COALESCE(p_etiqueta, ''));
  DECLARE v_obligatorio TINYINT DEFAULT (COALESCE(p_obligatorio, 0) <> 0);
  DECLARE v_orden       INT DEFAULT COALESCE(p_orden, 0);
  DECLARE v_opciones    JSON DEFAULT NULL;

  DECLARE EXIT HANDLER FOR SQLEXCEPTION
  BEGIN
    ROLLBACK;
    RESIGNAL;
  END;

  IF NOT REGEXP_LIKE(v_clave, '^[a-z][a-z0-9_]{0,39}$', 'c') THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'CAMPO_CLAVE_INVALIDA';
  END IF;
  IF CHAR_LENGTH(v_etiqueta) NOT BETWEEN 1 AND 80 THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'CAMPO_ETIQUETA_INVALIDA';
  END IF;
  IF p_tipo IS NULL OR p_tipo NOT IN ('texto', 'numero', 'fecha', 'lista') THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'CAMPO_TIPO_INVALIDO';
  END IF;
  IF v_orden NOT BETWEEN 0 AND 1000 THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'CAMPO_ORDEN_INVALIDO';
  END IF;
  IF p_tipo = 'lista' THEN
    IF p_opciones IS NULL OR JSON_TYPE(p_opciones) <> 'ARRAY'
       OR JSON_LENGTH(p_opciones) NOT BETWEEN 1 AND 50 THEN
      SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'CAMPO_OPCIONES_INVALIDAS';
    END IF;
    SET v_opciones = p_opciones;
  END IF;

  START TRANSACTION;
  IF NOT EXISTS (SELECT 1 FROM tenants WHERE id = p_tenant_id FOR UPDATE) THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'TENANT_NO_ENCONTRADO';
  END IF;
  IF (SELECT COUNT(*) FROM campos_personalizados WHERE tenant_id = p_tenant_id) >= 30 THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'CAMPO_LIMITE_ALCANZADO';
  END IF;
  IF EXISTS (SELECT 1 FROM campos_personalizados
              WHERE tenant_id = p_tenant_id AND clave = CONVERT(v_clave USING ascii) COLLATE ascii_bin) THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'CAMPO_CLAVE_DUPLICADA';
  END IF;

  INSERT INTO campos_personalizados (tenant_id, clave, etiqueta, tipo, opciones, obligatorio, orden)
  VALUES (p_tenant_id, v_clave, v_etiqueta, p_tipo, v_opciones, v_obligatorio, v_orden);
  SET p_id = LAST_INSERT_ID();

  CALL sp_auditoria_registrar(p_tenant_id, p_actor_id, p_ip, p_solicitud, 'campo.crear', 'campo', p_id,
    JSON_OBJECT('clave', v_clave, 'etiqueta', v_etiqueta, 'tipo', p_tipo, 'opciones', v_opciones,
      'obligatorio', v_obligatorio, 'orden', v_orden));
  COMMIT;
END;
