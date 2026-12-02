DROP PROCEDURE IF EXISTS sp_tenant_crear;

-- Crea un tenant con su configuración por defecto. Solo desde el tenant de plataforma (id 1).
CREATE PROCEDURE sp_tenant_crear(
  IN  p_tenant_id    BIGINT UNSIGNED,
  IN  p_actor_id     BIGINT UNSIGNED,
  IN  p_ip           VARCHAR(45),
  IN  p_solicitud    VARCHAR(32),
  IN  p_codigo       VARCHAR(64),
  IN  p_nombre       VARCHAR(255),
  IN  p_razon_social VARCHAR(255),
  IN  p_ruc          VARCHAR(32),
  OUT p_id           BIGINT UNSIGNED
)
BEGIN
  DECLARE v_codigo VARCHAR(64) DEFAULT TRIM(COALESCE(p_codigo, ''));
  DECLARE v_nombre VARCHAR(255) DEFAULT TRIM(COALESCE(p_nombre, ''));
  DECLARE v_razon  VARCHAR(255) DEFAULT TRIM(COALESCE(p_razon_social, ''));
  DECLARE v_ruc    VARCHAR(32) DEFAULT NULLIF(TRIM(COALESCE(p_ruc, '')), '');

  DECLARE EXIT HANDLER FOR SQLEXCEPTION
  BEGIN
    ROLLBACK;
    RESIGNAL;
  END;

  IF p_tenant_id IS NULL OR p_tenant_id <> 1 THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'NO_AUTORIZADO';
  END IF;
  IF NOT REGEXP_LIKE(v_codigo, '^[a-z0-9]([a-z0-9-]{0,30}[a-z0-9])?$', 'c') THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'TENANT_CODIGO_INVALIDO';
  END IF;
  IF v_codigo IN ('www', 'api', 'admin', 'app', 'mail', 'static', 'estaticos', 'salud', 't') THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'TENANT_CODIGO_RESERVADO';
  END IF;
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
  IF EXISTS (SELECT 1 FROM tenants WHERE codigo = CONVERT(v_codigo USING ascii) COLLATE ascii_bin) THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'TENANT_CODIGO_DUPLICADO';
  END IF;
  IF v_ruc IS NOT NULL
     AND EXISTS (SELECT 1 FROM tenants WHERE ruc = CONVERT(v_ruc USING ascii) COLLATE ascii_bin) THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'TENANT_RUC_DUPLICADO';
  END IF;

  INSERT INTO tenants (codigo, nombre, razon_social, ruc) VALUES (v_codigo, v_nombre, v_razon, v_ruc);
  SET p_id = LAST_INSERT_ID();
  INSERT INTO tenant_marca (tenant_id, estado) VALUES (p_id, 'borrador'), (p_id, 'publicada');
  INSERT INTO tenant_preferencias (tenant_id) VALUES (p_id);
  INSERT INTO tenant_seguridad (tenant_id) VALUES (p_id);

  CALL sp_auditoria_registrar(p_tenant_id, p_actor_id, p_ip, p_solicitud, 'tenant.crear', 'tenant', p_id,
    JSON_OBJECT('codigo', v_codigo, 'nombre', v_nombre, 'ruc', v_ruc));
  COMMIT;
END;
