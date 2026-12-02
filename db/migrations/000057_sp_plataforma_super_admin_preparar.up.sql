DROP PROCEDURE IF EXISTS sp_plataforma_super_admin_preparar;

-- Arranque de la plataforma (comando `baul crear-superadmin`): crea el primer super
-- administrador y le deja un código de acceso para definir su contraseña. Si ya existe
-- uno con ese correo, solo le renueva el código (recuperación de emergencia). Si existe
-- otro super administrador, se niega: los siguientes se gestionan desde la interfaz.
CREATE PROCEDURE sp_plataforma_super_admin_preparar(
  IN  p_tenant_id   BIGINT UNSIGNED,
  IN  p_correo      VARCHAR(512),
  IN  p_nombre      VARCHAR(255),
  IN  p_codigo_hash VARCHAR(64),
  IN  p_minutos     INT,
  OUT p_id          BIGINT UNSIGNED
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
  IF NOT REGEXP_LIKE(COALESCE(p_codigo_hash, ''), '^[0-9a-f]{64}$', 'c') THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'CODIGO_ACCESO_INVALIDO';
  END IF;
  IF COALESCE(p_minutos, 0) NOT BETWEEN 5 AND 4320 THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'CODIGO_ACCESO_VIGENCIA_INVALIDA';
  END IF;

  START TRANSACTION;
  IF NOT EXISTS (SELECT 1 FROM tenants WHERE id = p_tenant_id FOR UPDATE) THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'TENANT_NO_ENCONTRADO';
  END IF;

  SET p_id = (SELECT id FROM usuarios
               WHERE tenant_id = p_tenant_id AND correo = v_correo AND rol = 'super_admin');
  IF p_id IS NULL THEN
    IF EXISTS (SELECT 1 FROM usuarios WHERE tenant_id = p_tenant_id AND rol = 'super_admin') THEN
      SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'SUPER_ADMIN_YA_EXISTE';
    END IF;
    IF EXISTS (SELECT 1 FROM usuarios WHERE tenant_id = p_tenant_id AND correo = v_correo) THEN
      SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'USUARIO_CORREO_DUPLICADO';
    END IF;
    IF CHAR_LENGTH(v_nombre) NOT BETWEEN 2 AND 120 THEN
      SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'USUARIO_NOMBRE_INVALIDO';
    END IF;
    INSERT INTO usuarios (tenant_id, correo, nombre, rol) VALUES (p_tenant_id, v_correo, v_nombre, 'super_admin');
    SET p_id = LAST_INSERT_ID();
    CALL sp_auditoria_registrar(p_tenant_id, NULL, '', '', 'plataforma.super_admin.crear', 'usuario', p_id,
      JSON_OBJECT('correo', v_correo));
  ELSE
    UPDATE usuarios SET estado = 'activo', actualizado_en = UTC_TIMESTAMP(6)
     WHERE id = p_id AND tenant_id = p_tenant_id;
  END IF;

  DELETE FROM codigos_acceso WHERE usuario_id = p_id AND tenant_id = p_tenant_id;
  INSERT INTO codigos_acceso (usuario_id, tenant_id, codigo_hash, expira_en)
  VALUES (p_id, p_tenant_id, p_codigo_hash, UTC_TIMESTAMP(6) + INTERVAL p_minutos MINUTE);
  CALL sp_evento_seguridad_registrar(p_tenant_id, p_id, '', '', 'codigo_acceso_generado', 'línea de comandos');
  COMMIT;
END;
