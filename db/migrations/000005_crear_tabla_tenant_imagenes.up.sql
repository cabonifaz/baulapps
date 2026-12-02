CREATE TABLE tenant_imagenes (
  tenant_id BIGINT UNSIGNED NOT NULL,
  tipo      ENUM('logo','icono','favicon') NOT NULL,
  estado    ENUM('borrador','publicada') NOT NULL,
  contenido MEDIUMBLOB NOT NULL,
  mime      VARCHAR(32) CHARACTER SET ascii NOT NULL,
  sha256    CHAR(64) CHARACTER SET ascii NOT NULL,
  ancho     SMALLINT UNSIGNED NOT NULL,
  alto      SMALLINT UNSIGNED NOT NULL,
  creado_en DATETIME(6) NOT NULL DEFAULT (UTC_TIMESTAMP(6)),
  PRIMARY KEY (tenant_id, tipo, estado),
  CONSTRAINT fk_tenant_imagenes_tenant FOREIGN KEY (tenant_id) REFERENCES tenants (id),
  CONSTRAINT ck_tenant_imagenes_peso CHECK (OCTET_LENGTH(contenido) BETWEEN 1 AND 524288),
  CONSTRAINT ck_tenant_imagenes_mime CHECK (mime = 'image/png')
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;
