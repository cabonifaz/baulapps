-- Direcciones de retorno exactas de cada app (tabla global, depende de apps).
CREATE TABLE app_redirect_uris (
  id     BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  app_id BIGINT UNSIGNED NOT NULL,
  uri    VARCHAR(500) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  PRIMARY KEY (id),
  UNIQUE KEY uq_app_redirect_uris (app_id, uri),
  CONSTRAINT fk_app_redirect_uris_app FOREIGN KEY (app_id) REFERENCES apps (id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;
