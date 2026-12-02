DROP PROCEDURE IF EXISTS sp_sesion_cerrar;

-- Cierra una sesión del tenant (botón "Salir").
CREATE PROCEDURE sp_sesion_cerrar(
  IN p_tenant_id BIGINT UNSIGNED,
  IN p_ip        VARCHAR(45),
  IN p_solicitud VARCHAR(32),
  IN p_id_hash   VARCHAR(64)
)
BEGIN
  DECLARE v_usuario BIGINT UNSIGNED DEFAULT NULL;
  DECLARE v_hash    VARCHAR(64) CHARACTER SET ascii COLLATE ascii_bin
                    DEFAULT CONVERT(COALESCE(p_id_hash, '') USING ascii);

  DECLARE EXIT HANDLER FOR SQLEXCEPTION
  BEGIN
    ROLLBACK;
    RESIGNAL;
  END;

  START TRANSACTION;
  SELECT usuario_id INTO v_usuario FROM sesiones
   WHERE id_hash = v_hash AND tenant_id = p_tenant_id FOR UPDATE;
  IF v_usuario IS NOT NULL THEN
    DELETE FROM sesiones WHERE id_hash = v_hash AND tenant_id = p_tenant_id;
    CALL sp_evento_seguridad_registrar(p_tenant_id, v_usuario, p_ip, p_solicitud, 'sesion_cerrada', '');
  END IF;
  COMMIT;
END;
