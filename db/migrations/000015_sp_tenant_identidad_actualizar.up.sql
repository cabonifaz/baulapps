DROP PROCEDURE IF EXISTS sp_tenant_identidad_actualizar;

-- Actualiza nombre, razón social y RUC del tenant. El código no cambia: forma parte de sus direcciones.
CREATE PROCEDURE sp_tenant_identidad_actualizar(
  IN p_tenant_id    BIGINT UNSIGNED,
  IN p_actor_id     BIGINT UNSIGNED,
  IN p_ip           VARCHAR(45),
  IN p_solicitud    VARCHAR(32),
  IN p_nombre       VARCHAR(255),
  IN p_razon_social VARCHAR(255),
  IN p_ruc          VARCHAR(32)
)
BEGIN
  DECLARE v_nombre VARCHAR(255) DEFAULT TRIM(COALESCE(p_nombre, ''));
  DECLARE v_razon  VARCHAR(255) DEFAULT TRIM(COALESCE(p_razon_social, ''));
  DECLARE v_ruc    VARCHAR(32) DEFAULT NULLIF(TRIM(COALESCE(p_ruc, '')), '');
  DECLARE v_antes  JSON;

  DECLARE EXIT HANDLER FOR SQLEXCEPTION
  BEGIN
    ROLLBACK;
    RESIGNAL;
  END;

  IF CHAR_LENGTH(v_nombre) NOT BETWEEN 2 AND 120 THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'TENANT_NOMBRE_INVALIDO';
  END IF;
  IF CHAR_LENGTH(v_razon) > 200 THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'TENANT_RAZON_SOCIAL_INVALIDA';
  END IF;
  IF v_ruc IS NOT NULL AND NOT REGEXP_LIKE(v_ruc, '^[0-9]{11}$') THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'TENANT_RUC_INVALIDO';
  END IF;

  START TRANSACTION;
  SELECT JSON_OBJECT('nombre', nombre, 'razon_social', razon_social, 'ruc', ruc) INTO v_antes
    FROM tenants WHERE id = p_tenant_id FOR UPDATE;
  IF v_antes IS NULL THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'TENANT_NO_ENCONTRADO';
  END IF;
  IF v_ruc IS NOT NULL AND EXISTS (
       SELECT 1 FROM tenants
        WHERE ruc = CONVERT(v_ruc USING ascii) COLLATE ascii_bin AND id <> p_tenant_id) THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'TENANT_RUC_DUPLICADO';
  END IF;

  UPDATE tenants
     SET nombre = v_nombre, razon_social = v_razon, ruc = v_ruc, actualizado_en = UTC_TIMESTAMP(6)
   WHERE id = p_tenant_id;
  CALL sp_auditoria_registrar(p_tenant_id, p_actor_id, p_ip, p_solicitud, 'tenant.identidad.actualizar',
    'tenant', p_tenant_id, JSON_OBJECT('antes', v_antes,
      'despues', JSON_OBJECT('nombre', v_nombre, 'razon_social', v_razon, 'ruc', v_ruc)));
  COMMIT;
END;
