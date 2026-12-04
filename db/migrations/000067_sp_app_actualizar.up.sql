DROP PROCEDURE IF EXISTS sp_app_actualizar;

-- Modifica los datos de una app y reemplaza sus direcciones de retorno. Si cambia la
-- dirección de consulta de acceso, la app vuelve a quedar inactiva y sin probar.
-- Solo desde el tenant de plataforma.
CREATE PROCEDURE sp_app_actualizar(
  IN p_tenant_id     BIGINT UNSIGNED,
  IN p_actor_id      BIGINT UNSIGNED,
  IN p_ip            VARCHAR(45),
  IN p_solicitud     VARCHAR(32),
  IN p_app_id        BIGINT UNSIGNED,
  IN p_nombre        VARCHAR(255),
  IN p_descripcion   VARCHAR(1000),
  IN p_url_inicio    VARCHAR(600),
  IN p_url_logout    VARCHAR(600),
  IN p_url_acceso    VARCHAR(600),
  IN p_redirect_uris JSON
)
BEGIN
  DECLARE v_nombre          VARCHAR(255) DEFAULT TRIM(COALESCE(p_nombre, ''));
  DECLARE v_acceso_anterior VARCHAR(500);
  DECLARE v_cambio_acceso   TINYINT DEFAULT 0;

  DECLARE EXIT HANDLER FOR SQLEXCEPTION
  BEGIN
    ROLLBACK;
    RESIGNAL;
  END;

  CALL sp_app_validar(p_tenant_id, p_nombre, p_descripcion, p_url_inicio, p_url_logout, p_url_acceso, p_redirect_uris);

  START TRANSACTION;
  SELECT url_acceso INTO v_acceso_anterior FROM apps WHERE id = p_app_id FOR UPDATE;
  IF v_acceso_anterior IS NULL THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'APP_NO_ENCONTRADA';
  END IF;
  IF EXISTS (SELECT 1 FROM apps WHERE nombre = v_nombre AND id <> p_app_id) THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'APP_NOMBRE_DUPLICADO';
  END IF;
  SET v_cambio_acceso = (v_acceso_anterior <> p_url_acceso COLLATE utf8mb4_bin);

  UPDATE apps
     SET nombre = v_nombre,
         descripcion = TRIM(COALESCE(p_descripcion, '')),
         url_inicio = p_url_inicio,
         url_logout = COALESCE(p_url_logout, ''),
         url_acceso = p_url_acceso,
         estado = IF(v_cambio_acceso, 'inactiva', estado),
         probada_en = IF(v_cambio_acceso, NULL, probada_en),
         actualizado_en = UTC_TIMESTAMP(6)
   WHERE id = p_app_id;

  DELETE FROM app_redirect_uris WHERE app_id = p_app_id;
  INSERT INTO app_redirect_uris (app_id, uri)
  SELECT p_app_id, j.uri
    FROM JSON_TABLE(p_redirect_uris, '$[*]' COLUMNS (uri VARCHAR(600) COLLATE utf8mb4_bin PATH '$')) AS j;

  CALL sp_auditoria_registrar(p_tenant_id, p_actor_id, p_ip, p_solicitud, 'app.actualizar', 'app', p_app_id,
    JSON_OBJECT('nombre', v_nombre, 'url_inicio', p_url_inicio, 'url_logout', COALESCE(p_url_logout, ''),
      'url_acceso', p_url_acceso, 'redirect_uris', p_redirect_uris, 'vuelve_a_inactiva', v_cambio_acceso));
  COMMIT;
END;
