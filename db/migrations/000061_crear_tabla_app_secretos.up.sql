-- Secretos de las apps confidenciales. Solo se guarda el sha256 del secreto (32 bytes aleatorios).
CREATE TABLE app_secretos (
  id          BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  app_id      BIGINT UNSIGNED NOT NULL,
  hash        CHAR(64) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  creado_en   DATETIME(6) NOT NULL DEFAULT (UTC_TIMESTAMP(6)),
  expira_en   DATETIME(6) NULL,
  revocado_en DATETIME(6) NULL,
  PRIMARY KEY (id),
  UNIQUE KEY uq_app_secretos_hash (hash),
  KEY ix_app_secretos_app (app_id),
  CONSTRAINT fk_app_secretos_app FOREIGN KEY (app_id) REFERENCES apps (id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;
