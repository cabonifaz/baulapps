DROP PROCEDURE IF EXISTS sp_app_validar;

-- Valida los datos comunes de una app. Lo llaman sp_app_crear y sp_app_actualizar.
-- Solo desde el tenant de plataforma (id 1).
CREATE PROCEDURE sp_app_validar(
  IN p_tenant_id     BIGINT UNSIGNED,
  IN p_nombre        VARCHAR(255),
  IN p_descripcion   VARCHAR(1000),
  IN p_url_inicio    VARCHAR(600),
  IN p_url_logout    VARCHAR(600),
  IN p_url_acceso    VARCHAR(600),
  IN p_redirect_uris JSON
)
BEGIN
  DECLARE v_total     INT DEFAULT 0;
  DECLARE v_distintas INT DEFAULT 0;
  DECLARE v_invalidas INT DEFAULT 0;

  IF p_tenant_id IS NULL OR p_tenant_id <> 1 THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'NO_AUTORIZADO';
  END IF;
  IF CHAR_LENGTH(TRIM(COALESCE(p_nombre, ''))) NOT BETWEEN 2 AND 80 THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'APP_NOMBRE_INVALIDO';
  END IF;
  IF CHAR_LENGTH(COALESCE(p_descripcion, '')) > 300 THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'APP_DESCRIPCION_INVALIDA';
  END IF;
  IF NOT REGEXP_LIKE(COALESCE(p_url_inicio, ''), '^https?://[!-~]{1,490}$', 'c') THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'APP_URL_INICIO_INVALIDA';
  END IF;
  IF COALESCE(p_url_logout, '') <> '' AND NOT REGEXP_LIKE(p_url_logout, '^https?://[!-~]{1,490}$', 'c') THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'APP_URL_LOGOUT_INVALIDA';
  END IF;
  IF NOT REGEXP_LIKE(COALESCE(p_url_acceso, ''), '^https?://[!-~]{1,490}$', 'c') THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'APP_URL_ACCESO_INVALIDA';
  END IF;
  IF p_redirect_uris IS NULL OR JSON_TYPE(p_redirect_uris) <> 'ARRAY'
     OR JSON_LENGTH(p_redirect_uris) NOT BETWEEN 1 AND 10 THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'APP_REDIRECT_URIS_INVALIDAS';
  END IF;

  SELECT COUNT(*), COUNT(DISTINCT j.uri),
         COALESCE(SUM(j.uri IS NULL OR INSTR(j.uri, '#') > 0
                      OR NOT REGEXP_LIKE(j.uri, '^https?://[!-~]{1,490}$', 'c')), 0)
    INTO v_total, v_distintas, v_invalidas
    FROM JSON_TABLE(p_redirect_uris, '$[*]'
           COLUMNS (uri VARCHAR(600) COLLATE utf8mb4_bin PATH '$' NULL ON ERROR)) AS j;
  IF v_invalidas > 0 THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'APP_REDIRECT_URI_INVALIDA';
  END IF;
  IF v_distintas <> v_total THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'APP_REDIRECT_URI_DUPLICADA';
  END IF;
END;
