-- Aplicaciones registradas en la plataforma. Tabla global: una app puede habilitarse para varios tenants.
CREATE TABLE apps (
  id             BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  client_id      CHAR(32) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  nombre         VARCHAR(80) NOT NULL,
  descripcion    VARCHAR(300) NOT NULL DEFAULT '',
  tipo           ENUM('confidencial','publica') NOT NULL,
  url_inicio     VARCHAR(500) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  url_logout     VARCHAR(500) CHARACTER SET ascii COLLATE ascii_bin NOT NULL DEFAULT '',
  url_acceso     VARCHAR(500) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  estado         ENUM('inactiva','activa') NOT NULL DEFAULT 'inactiva',
  probada_en     DATETIME(6) NULL,
  icono          MEDIUMBLOB NULL,
  icono_sha256   CHAR(64) CHARACTER SET ascii NULL,
  creado_en      DATETIME(6) NOT NULL DEFAULT (UTC_TIMESTAMP(6)),
  actualizado_en DATETIME(6) NOT NULL DEFAULT (UTC_TIMESTAMP(6)),
  PRIMARY KEY (id),
  UNIQUE KEY uq_apps_client_id (client_id),
  UNIQUE KEY uq_apps_nombre (nombre),
  CONSTRAINT ck_apps_icono_peso CHECK (icono IS NULL OR OCTET_LENGTH(icono) BETWEEN 1 AND 524288)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;
