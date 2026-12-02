DROP PROCEDURE IF EXISTS sp_usuario_crear;

-- Crea un usuario del tenant, sin contraseña: la define él mismo con un código de acceso.
CREATE PROCEDURE sp_usuario_crear(
  IN  p_tenant_id BIGINT UNSIGNED,
  IN  p_actor_id  BIGINT UNSIGNED,
  IN  p_ip        VARCHAR(45),
  IN  p_solicitud VARCHAR(32),
  IN  p_correo    VARCHAR(512),
  IN  p_nombre    VARCHAR(255),
  IN  p_rol       VARCHAR(16),
  IN  p_campos    JSON,
  OUT p_id        BIGINT UNSIGNED
)
BEGIN
  DECLARE v_correo VARCHAR(512) DEFAULT LOWER(TRIM(COALESCE(p_correo, '')));
  DECLARE v_nombre VARCHAR(255) DEFAULT TRIM(COALESCE(p_nombre, ''));

  DECLARE EXIT HANDLER FOR SQLEXCEPTION
  BEGIN
    ROLLBACK;
    RESIGNAL;
  END;

  IF CHAR_LENGTH(v_correo) > 254
     OR NOT REGEXP_LIKE(v_correo, '^[^@[:space:]]+@[^@[:space:]]+[.][^@[:space:]]+$') THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'USUARIO_CORREO_INVALIDO';
  END IF;
  IF CHAR_LENGTH(v_nombre) NOT BETWEEN 2 AND 120 THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'USUARIO_NOMBRE_INVALIDO';
  END IF;
  IF p_rol IS NULL OR p_rol NOT IN ('usuario', 'admin_tenant', 'super_admin') THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'USUARIO_ROL_INVALIDO';
  END IF;
  -- Solo un super administrador activo puede crear a otro, y solo en la plataforma.
  IF p_rol = 'super_admin' AND (p_tenant_id <> 1 OR NOT EXISTS (
       SELECT 1 FROM usuarios
        WHERE id = p_actor_id AND tenant_id = p_tenant_id AND rol = 'super_admin' AND estado = 'activo')) THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'NO_AUTORIZADO';
  END IF;

  START TRANSACTION;
  IF NOT EXISTS (SELECT 1 FROM tenants WHERE id = p_tenant_id FOR UPDATE) THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'TENANT_NO_ENCONTRADO';
  END IF;
  IF EXISTS (SELECT 1 FROM usuarios WHERE tenant_id = p_tenant_id AND correo = v_correo) THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'USUARIO_CORREO_DUPLICADO';
  END IF;

  INSERT INTO usuarios (tenant_id, correo, nombre, rol) VALUES (p_tenant_id, v_correo, v_nombre, p_rol);
  SET p_id = LAST_INSERT_ID();
  CALL sp_usuario_campos_guardar(p_tenant_id, p_id, p_campos);

  CALL sp_auditoria_registrar(p_tenant_id, p_actor_id, p_ip, p_solicitud, 'usuario.crear', 'usuario', p_id,
    JSON_OBJECT('correo', v_correo, 'nombre', v_nombre, 'rol', p_rol));
  COMMIT;
END;
