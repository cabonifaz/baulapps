-- Apps habilitadas para cada tenant y cómo las presenta su baúl.
CREATE TABLE tenant_apps (
  tenant_id      BIGINT UNSIGNED NOT NULL,
  app_id         BIGINT UNSIGNED NOT NULL,
  visible        TINYINT(1) NOT NULL DEFAULT 1,
  orden          SMALLINT UNSIGNED NOT NULL DEFAULT 0,
  nombre_visible VARCHAR(80) NOT NULL DEFAULT '',
  creado_en      DATETIME(6) NOT NULL DEFAULT (UTC_TIMESTAMP(6)),
  actualizado_en DATETIME(6) NOT NULL DEFAULT (UTC_TIMESTAMP(6)),
  PRIMARY KEY (tenant_id, app_id),
  KEY ix_tenant_apps_app (app_id),
  CONSTRAINT fk_tenant_apps_tenant FOREIGN KEY (tenant_id) REFERENCES tenants (id),
  CONSTRAINT fk_tenant_apps_app FOREIGN KEY (app_id) REFERENCES apps (id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;
