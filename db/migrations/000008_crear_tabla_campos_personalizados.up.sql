CREATE TABLE campos_personalizados (
  id             BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  tenant_id      BIGINT UNSIGNED NOT NULL,
  clave          VARCHAR(40) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  etiqueta       VARCHAR(80) NOT NULL,
  tipo           ENUM('texto','numero','fecha','lista') NOT NULL,
  opciones       JSON NULL,
  obligatorio    TINYINT(1) NOT NULL DEFAULT 0,
  orden          SMALLINT UNSIGNED NOT NULL DEFAULT 0,
  activo         TINYINT(1) NOT NULL DEFAULT 1,
  creado_en      DATETIME(6) NOT NULL DEFAULT (UTC_TIMESTAMP(6)),
  actualizado_en DATETIME(6) NOT NULL DEFAULT (UTC_TIMESTAMP(6)),
  PRIMARY KEY (id),
  UNIQUE KEY uq_campos_personalizados_clave (tenant_id, clave),
  CONSTRAINT fk_campos_personalizados_tenant FOREIGN KEY (tenant_id) REFERENCES tenants (id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;
