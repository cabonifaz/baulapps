-- Llaves con las que la plataforma firma sus tokens. Tabla global. La parte privada se
-- guarda cifrada con la llave maestra (AES-256-GCM); solo puede haber una llave activa.
CREATE TABLE llaves_firma (
  id              BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  kid             CHAR(32) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  algoritmo       VARCHAR(8) CHARACTER SET ascii NOT NULL,
  publica         VARCHAR(2000) CHARACTER SET ascii NOT NULL,
  privada_cifrada VARBINARY(4096) NOT NULL,
  estado          ENUM('activa','anterior','retirada') NOT NULL DEFAULT 'activa',
  unica_activa    TINYINT GENERATED ALWAYS AS (IF(estado = 'activa', 1, NULL)) STORED,
  creado_en       DATETIME(6) NOT NULL DEFAULT (UTC_TIMESTAMP(6)),
  PRIMARY KEY (id),
  UNIQUE KEY uq_llaves_firma_kid (kid),
  UNIQUE KEY uq_llaves_firma_activa (unica_activa)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;
