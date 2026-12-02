CREATE TABLE tenant_preferencias (
  tenant_id      BIGINT UNSIGNED NOT NULL,
  zona_horaria   VARCHAR(64) CHARACTER SET ascii NOT NULL DEFAULT 'America/Lima',
  idioma         VARCHAR(5) CHARACTER SET ascii NOT NULL DEFAULT 'es',
  actualizado_en DATETIME(6) NOT NULL DEFAULT (UTC_TIMESTAMP(6)),
  PRIMARY KEY (tenant_id),
  CONSTRAINT fk_tenant_preferencias_tenant FOREIGN KEY (tenant_id) REFERENCES tenants (id),
  CONSTRAINT ck_tenant_preferencias_idioma CHECK (idioma IN ('es','en'))
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

INSERT INTO tenant_preferencias (tenant_id) SELECT id FROM tenants;
