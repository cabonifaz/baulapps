DROP PROCEDURE IF EXISTS sp_app_crear;

-- Registra una app. Una app confidencial nace con su primer secreto (solo el hash).
-- Solo desde el tenant de plataforma.
CREATE PROCEDURE sp_app_crear(
  IN  p_tenant_id     BIGINT UNSIGNED,
  IN  p_actor_id      BIGINT UNSIGNED,
  IN  p_ip            VARCHAR(45),
  IN  p_solicitud     VARCHAR(32),
  IN  p_client_id     VARCHAR(64),
  IN  p_nombre        VARCHAR(255),
  IN  p_descripcion   VARCHAR(1000),
  IN  p_tipo          VARCHAR(16),
  IN  p_url_inicio    VARCHAR(600),
  IN  p_url_logout    VARCHAR(600),
  IN  p_url_acceso    VARCHAR(600),
  IN  p_redirect_uris JSON,
  IN  p_secreto_hash  VARCHAR(64),
  OUT p_id            BIGINT UNSIGNED
)
BEGIN
  DECLARE v_nombre VARCHAR(255) DEFAULT TRIM(COALESCE(p_nombre, ''));

  DECLARE EXIT HANDLER FOR SQLEXCEPTION
  BEGIN
    ROLLBACK;
    RESIGNAL;
  END;

  CALL sp_app_validar(p_tenant_id, p_nombre, p_descripcion, p_url_inicio, p_url_logout, p_url_acceso, p_redirect_uris);
  IF NOT REGEXP_LIKE(COALESCE(p_client_id, ''), '^[0-9a-f]{32}$', 'c') THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'APP_CLIENT_ID_INVALIDO';
  END IF;
  IF p_tipo IS NULL OR p_tipo NOT IN ('confidencial', 'publica') THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'APP_TIPO_INVALIDO';
  END IF;
  IF p_tipo = 'confidencial' AND NOT REGEXP_LIKE(COALESCE(p_secreto_hash, ''), '^[0-9a-f]{64}$', 'c') THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'APP_SECRETO_INVALIDO';
  END IF;
  IF p_tipo = 'publica' AND p_secreto_hash IS NOT NULL THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'APP_SECRETO_INVALIDO';
  END IF;

  START TRANSACTION;
  IF EXISTS (SELECT 1 FROM apps WHERE nombre = v_nombre) THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'APP_NOMBRE_DUPLICADO';
  END IF;

  INSERT INTO apps (client_id, nombre, descripcion, tipo, url_inicio, url_logout, url_acceso)
  VALUES (p_client_id, v_nombre, TRIM(COALESCE(p_descripcion, '')), p_tipo, p_url_inicio,
          COALESCE(p_url_logout, ''), p_url_acceso);
  SET p_id = LAST_INSERT_ID();

  INSERT INTO app_redirect_uris (app_id, uri)
  SELECT p_id, j.uri
    FROM JSON_TABLE(p_redirect_uris, '$[*]' COLUMNS (uri VARCHAR(600) COLLATE utf8mb4_bin PATH '$')) AS j;

  IF p_tipo = 'confidencial' THEN
    INSERT INTO app_secretos (app_id, hash) VALUES (p_id, p_secreto_hash);
  END IF;

  CALL sp_auditoria_registrar(p_tenant_id, p_actor_id, p_ip, p_solicitud, 'app.crear', 'app', p_id,
    JSON_OBJECT('nombre', v_nombre, 'tipo', p_tipo, 'client_id', p_client_id, 'url_inicio', p_url_inicio,
      'url_acceso', p_url_acceso, 'redirect_uris', p_redirect_uris));
  CALL sp_evento_seguridad_registrar(p_tenant_id, p_actor_id, p_ip, p_solicitud, 'app_creada', CONCAT('app ', p_id));
  COMMIT;
END;
