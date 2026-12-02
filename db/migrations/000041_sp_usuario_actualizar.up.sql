DROP PROCEDURE IF EXISTS sp_usuario_actualizar;

-- Actualiza nombre, rol, estado y campos personalizados de un usuario del tenant.
-- Nadie cambia su propio rol ni se desactiva a sí mismo; siempre queda un administrador
-- activo; solo un super administrador modifica a otro. Si cambia el rol o se
-- desactiva, cierra las sesiones del usuario.
CREATE PROCEDURE sp_usuario_actualizar(
  IN p_tenant_id BIGINT UNSIGNED,
  IN p_actor_id  BIGINT UNSIGNED,
  IN p_ip        VARCHAR(45),
  IN p_solicitud VARCHAR(32),
  IN p_id        BIGINT UNSIGNED,
  IN p_nombre    VARCHAR(255),
  IN p_rol       VARCHAR(16),
  IN p_estado    VARCHAR(16),
  IN p_campos    JSON
)
BEGIN
  DECLARE v_nombre        VARCHAR(255) DEFAULT TRIM(COALESCE(p_nombre, ''));
  DECLARE v_rol_actual    VARCHAR(16);
  DECLARE v_estado_actual VARCHAR(16);
  DECLARE v_nombre_actual VARCHAR(120);
  DECLARE v_rol_nuevo     VARCHAR(16);
  DECLARE v_era_admin     TINYINT;
  DECLARE v_sera_admin    TINYINT;

  DECLARE EXIT HANDLER FOR SQLEXCEPTION
  BEGIN
    ROLLBACK;
    RESIGNAL;
  END;

  IF CHAR_LENGTH(v_nombre) NOT BETWEEN 2 AND 120 THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'USUARIO_NOMBRE_INVALIDO';
  END IF;
  IF p_estado IS NULL OR p_estado NOT IN ('activo', 'inactivo') THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'USUARIO_ESTADO_INVALIDO';
  END IF;

  START TRANSACTION;
  SELECT rol, estado, nombre INTO v_rol_actual, v_estado_actual, v_nombre_actual
    FROM usuarios WHERE id = p_id AND tenant_id = p_tenant_id FOR UPDATE;
  IF v_rol_actual IS NULL THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'USUARIO_NO_ENCONTRADO';
  END IF;

  IF p_rol IS NULL OR p_rol NOT IN ('usuario', 'admin_tenant', 'super_admin') THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'USUARIO_ROL_INVALIDO';
  END IF;
  SET v_rol_nuevo = p_rol;

  -- Tocar a un super administrador, u otorgar ese rol, exige ser super administrador activo.
  IF (v_rol_actual = 'super_admin' OR v_rol_nuevo = 'super_admin') AND (p_tenant_id <> 1 OR NOT EXISTS (
       SELECT 1 FROM usuarios
        WHERE id = p_actor_id AND tenant_id = p_tenant_id AND rol = 'super_admin' AND estado = 'activo')) THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'NO_AUTORIZADO';
  END IF;

  SET v_era_admin  = (v_rol_actual IN ('admin_tenant', 'super_admin') AND v_estado_actual = 'activo');
  SET v_sera_admin = (v_rol_nuevo IN ('admin_tenant', 'super_admin') AND p_estado = 'activo');

  IF p_actor_id IS NOT NULL AND p_actor_id = p_id
     AND (p_estado <> 'activo' OR v_rol_nuevo <> v_rol_actual) THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'USUARIO_NO_PUEDE_DEGRADARSE';
  END IF;
  IF v_era_admin AND NOT v_sera_admin AND NOT EXISTS (
       SELECT 1 FROM usuarios
        WHERE tenant_id = p_tenant_id AND id <> p_id AND estado = 'activo'
          AND rol IN ('admin_tenant', 'super_admin')) THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'USUARIO_ULTIMO_ADMINISTRADOR';
  END IF;
  IF v_rol_actual = 'super_admin' AND v_estado_actual = 'activo'
     AND NOT (v_rol_nuevo = 'super_admin' AND p_estado = 'activo') AND NOT EXISTS (
       SELECT 1 FROM usuarios
        WHERE tenant_id = p_tenant_id AND id <> p_id AND estado = 'activo' AND rol = 'super_admin') THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'USUARIO_ULTIMO_ADMINISTRADOR';
  END IF;

  UPDATE usuarios
     SET nombre = v_nombre, rol = v_rol_nuevo, estado = p_estado, actualizado_en = UTC_TIMESTAMP(6)
   WHERE id = p_id AND tenant_id = p_tenant_id;
  CALL sp_usuario_campos_guardar(p_tenant_id, p_id, p_campos);

  IF v_rol_nuevo <> v_rol_actual OR p_estado <> v_estado_actual THEN
    DELETE FROM sesiones WHERE usuario_id = p_id AND tenant_id = p_tenant_id;
  END IF;
  IF v_rol_nuevo <> v_rol_actual THEN
    CALL sp_evento_seguridad_registrar(p_tenant_id, p_id, p_ip, p_solicitud, 'rol_cambiado',
      CONCAT(v_rol_actual, ' -> ', v_rol_nuevo));
  END IF;
  IF p_estado <> v_estado_actual THEN
    CALL sp_evento_seguridad_registrar(p_tenant_id, p_id, p_ip, p_solicitud, 'estado_cambiado',
      CONCAT(v_estado_actual, ' -> ', p_estado));
  END IF;

  CALL sp_auditoria_registrar(p_tenant_id, p_actor_id, p_ip, p_solicitud, 'usuario.actualizar', 'usuario', p_id,
    JSON_OBJECT('antes', JSON_OBJECT('nombre', v_nombre_actual, 'rol', v_rol_actual, 'estado', v_estado_actual),
                'despues', JSON_OBJECT('nombre', v_nombre, 'rol', v_rol_nuevo, 'estado', p_estado)));
  COMMIT;
END;
