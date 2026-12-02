DROP PROCEDURE IF EXISTS sp_tenant_administrador_crear;

-- Operación de plataforma: el super administrador crea un administrador en otro tenant
-- y le deja un código de acceso para que defina su contraseña. p_tenant_id es el tenant
-- del actor y debe ser el de la plataforma (id = 1); p_tenant_destino es el tenant
-- sobre el que se opera, como entidad.
CREATE PROCEDURE sp_tenant_administrador_crear(
  IN  p_tenant_id      BIGINT UNSIGNED,
  IN  p_actor_id       BIGINT UNSIGNED,
  IN  p_ip             VARCHAR(45),
  IN  p_solicitud      VARCHAR(32),
  IN  p_tenant_destino BIGINT UNSIGNED,
  IN  p_correo         VARCHAR(512),
  IN  p_nombre         VARCHAR(255),
  IN  p_codigo_hash    VARCHAR(64),
  IN  p_minutos        INT,
  OUT p_id             BIGINT UNSIGNED
)
BEGIN
  DECLARE v_correo VARCHAR(512) DEFAULT LOWER(TRIM(COALESCE(p_correo, '')));
  DECLARE v_nombre VARCHAR(255) DEFAULT TRIM(COALESCE(p_nombre, ''));

  DECLARE EXIT HANDLER FOR SQLEXCEPTION
  BEGIN
    ROLLBACK;
    RESIGNAL;
  END;

  IF p_tenant_id IS NULL OR p_tenant_id <> 1 THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'NO_AUTORIZADO';
  END IF;
  IF CHAR_LENGTH(v_correo) > 254
     OR NOT REGEXP_LIKE(v_correo, '^[^@[:space:]]+@[^@[:space:]]+[.][^@[:space:]]+$') THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'USUARIO_CORREO_INVALIDO';
  END IF;
  IF CHAR_LENGTH(v_nombre) NOT BETWEEN 2 AND 120 THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'USUARIO_NOMBRE_INVALIDO';
  END IF;
  IF NOT REGEXP_LIKE(COALESCE(p_codigo_hash, ''), '^[0-9a-f]{64}$', 'c') THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'CODIGO_ACCESO_INVALIDO';
  END IF;
  IF COALESCE(p_minutos, 0) NOT BETWEEN 5 AND 4320 THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'CODIGO_ACCESO_VIGENCIA_INVALIDA';
  END IF;

  START TRANSACTION;
  IF p_tenant_destino IS NULL OR p_tenant_destino = 1
     OR NOT EXISTS (SELECT 1 FROM tenants WHERE id = p_tenant_destino FOR UPDATE) THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'TENANT_NO_ENCONTRADO';
  END IF;
  IF EXISTS (SELECT 1 FROM usuarios WHERE tenant_id = p_tenant_destino AND correo = v_correo) THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'USUARIO_CORREO_DUPLICADO';
  END IF;

  INSERT INTO usuarios (tenant_id, correo, nombre, rol)
  VALUES (p_tenant_destino, v_correo, v_nombre, 'admin_tenant');
  SET p_id = LAST_INSERT_ID();
  INSERT INTO codigos_acceso (usuario_id, tenant_id, codigo_hash, expira_en)
  VALUES (p_id, p_tenant_destino, p_codigo_hash, UTC_TIMESTAMP(6) + INTERVAL p_minutos MINUTE);

  CALL sp_evento_seguridad_registrar(p_tenant_destino, p_id, p_ip, p_solicitud, 'codigo_acceso_generado',
    'creado por la plataforma');
  CALL sp_auditoria_registrar(p_tenant_id, p_actor_id, p_ip, p_solicitud, 'tenant.administrador.crear',
    'tenant', p_tenant_destino, JSON_OBJECT('correo', v_correo, 'nombre', v_nombre));
  COMMIT;
END;
