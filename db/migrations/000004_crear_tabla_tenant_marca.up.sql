CREATE TABLE tenant_marca (
  tenant_id        BIGINT UNSIGNED NOT NULL,
  estado           ENUM('borrador','publicada') NOT NULL,
  color_primario   CHAR(7) CHARACTER SET ascii NOT NULL DEFAULT '#1F3A5F',
  color_secundario CHAR(7) CHARACTER SET ascii NOT NULL DEFAULT '#5B4636',
  color_acento     CHAR(7) CHARACTER SET ascii NOT NULL DEFAULT '#B45309',
  texto_login      VARCHAR(500) NOT NULL DEFAULT '',
  version          INT UNSIGNED NOT NULL DEFAULT 1,
  actualizado_en   DATETIME(6) NOT NULL DEFAULT (UTC_TIMESTAMP(6)),
  PRIMARY KEY (tenant_id, estado),
  CONSTRAINT fk_tenant_marca_tenant FOREIGN KEY (tenant_id) REFERENCES tenants (id),
  CONSTRAINT ck_tenant_marca_primario CHECK (color_primario REGEXP '^#[0-9A-F]{6}$'),
  CONSTRAINT ck_tenant_marca_secundario CHECK (color_secundario REGEXP '^#[0-9A-F]{6}$'),
  CONSTRAINT ck_tenant_marca_acento CHECK (color_acento REGEXP '^#[0-9A-F]{6}$')
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

INSERT INTO tenant_marca (tenant_id, estado) SELECT id, 'borrador' FROM tenants;
INSERT INTO tenant_marca (tenant_id, estado) SELECT id, 'publicada' FROM tenants;
