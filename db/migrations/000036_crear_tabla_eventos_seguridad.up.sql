CREATE TABLE eventos_seguridad (
  id         BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  tenant_id  BIGINT UNSIGNED NOT NULL,
  usuario_id BIGINT UNSIGNED NULL,
  evento     VARCHAR(64) NOT NULL,
  detalle    VARCHAR(255) NOT NULL DEFAULT '',
  ip         VARCHAR(45) NOT NULL DEFAULT '',
  solicitud  VARCHAR(32) NOT NULL DEFAULT '',
  creado_en  DATETIME(6) NOT NULL DEFAULT (UTC_TIMESTAMP(6)),
  PRIMARY KEY (id),
  KEY ix_eventos_seguridad_tenant (tenant_id, id),
  CONSTRAINT fk_eventos_seguridad_tenant FOREIGN KEY (tenant_id) REFERENCES tenants (id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;
