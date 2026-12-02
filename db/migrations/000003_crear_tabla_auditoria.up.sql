CREATE TABLE auditoria (
  id         BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  tenant_id  BIGINT UNSIGNED NOT NULL,
  actor_id   BIGINT UNSIGNED NULL,
  accion     VARCHAR(64) NOT NULL,
  entidad    VARCHAR(64) NOT NULL,
  entidad_id VARCHAR(64) NOT NULL DEFAULT '',
  detalle    JSON NULL,
  ip         VARCHAR(45) NOT NULL DEFAULT '',
  solicitud  VARCHAR(32) NOT NULL DEFAULT '',
  creado_en  DATETIME(6) NOT NULL DEFAULT (UTC_TIMESTAMP(6)),
  PRIMARY KEY (id),
  KEY ix_auditoria_tenant_fecha (tenant_id, id),
  CONSTRAINT fk_auditoria_tenant FOREIGN KEY (tenant_id) REFERENCES tenants (id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;
