DROP PROCEDURE IF EXISTS sp_tenant_seguridad_actualizar;

-- Actualiza la política de seguridad del tenant dentro de los rangos permitidos.
CREATE PROCEDURE sp_tenant_seguridad_actualizar(
  IN p_tenant_id                BIGINT UNSIGNED,
  IN p_actor_id                 BIGINT UNSIGNED,
  IN p_ip                       VARCHAR(45),
  IN p_solicitud                VARCHAR(32),
  IN p_mfa_obligatorio          TINYINT,
  IN p_sesion_minutos           INT,
  IN p_clave_longitud_minima    INT,
  IN p_clave_requiere_mayuscula TINYINT,
  IN p_clave_requiere_numero    TINYINT,
  IN p_clave_requiere_simbolo   TINYINT,
  IN p_max_intentos             INT,
  IN p_bloqueo_minutos          INT
)
BEGIN
  DECLARE v_antes     JSON;
  DECLARE v_mfa       TINYINT DEFAULT (COALESCE(p_mfa_obligatorio, 0) <> 0);
  DECLARE v_mayuscula TINYINT DEFAULT (COALESCE(p_clave_requiere_mayuscula, 0) <> 0);
  DECLARE v_numero    TINYINT DEFAULT (COALESCE(p_clave_requiere_numero, 0) <> 0);
  DECLARE v_simbolo   TINYINT DEFAULT (COALESCE(p_clave_requiere_simbolo, 0) <> 0);

  DECLARE EXIT HANDLER FOR SQLEXCEPTION
  BEGIN
    ROLLBACK;
    RESIGNAL;
  END;

  IF COALESCE(p_sesion_minutos, 0) NOT BETWEEN 5 AND 1440 THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'SEGURIDAD_SESION_INVALIDA';
  END IF;
  IF COALESCE(p_clave_longitud_minima, 0) NOT BETWEEN 12 AND 128 THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'SEGURIDAD_LONGITUD_INVALIDA';
  END IF;
  IF COALESCE(p_max_intentos, 0) NOT BETWEEN 3 AND 10 THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'SEGURIDAD_INTENTOS_INVALIDOS';
  END IF;
  IF COALESCE(p_bloqueo_minutos, 0) NOT BETWEEN 1 AND 1440 THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'SEGURIDAD_BLOQUEO_INVALIDO';
  END IF;

  START TRANSACTION;
  SELECT JSON_OBJECT('mfa_obligatorio', mfa_obligatorio, 'sesion_minutos', sesion_minutos,
           'clave_longitud_minima', clave_longitud_minima, 'clave_requiere_mayuscula', clave_requiere_mayuscula,
           'clave_requiere_numero', clave_requiere_numero, 'clave_requiere_simbolo', clave_requiere_simbolo,
           'max_intentos', max_intentos, 'bloqueo_minutos', bloqueo_minutos)
    INTO v_antes
    FROM tenant_seguridad WHERE tenant_id = p_tenant_id FOR UPDATE;
  IF v_antes IS NULL THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'TENANT_NO_ENCONTRADO';
  END IF;

  UPDATE tenant_seguridad
     SET mfa_obligatorio = v_mfa,
         sesion_minutos = p_sesion_minutos,
         clave_longitud_minima = p_clave_longitud_minima,
         clave_requiere_mayuscula = v_mayuscula,
         clave_requiere_numero = v_numero,
         clave_requiere_simbolo = v_simbolo,
         max_intentos = p_max_intentos,
         bloqueo_minutos = p_bloqueo_minutos,
         actualizado_en = UTC_TIMESTAMP(6)
   WHERE tenant_id = p_tenant_id;
  CALL sp_auditoria_registrar(p_tenant_id, p_actor_id, p_ip, p_solicitud, 'seguridad.actualizar',
    'seguridad', p_tenant_id, JSON_OBJECT('antes', v_antes,
      'despues', JSON_OBJECT('mfa_obligatorio', v_mfa, 'sesion_minutos', p_sesion_minutos,
        'clave_longitud_minima', p_clave_longitud_minima, 'clave_requiere_mayuscula', v_mayuscula,
        'clave_requiere_numero', v_numero, 'clave_requiere_simbolo', v_simbolo,
        'max_intentos', p_max_intentos, 'bloqueo_minutos', p_bloqueo_minutos)));
  COMMIT;
END;
