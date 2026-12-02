CREATE TABLE usuario_mfa (
  tenant_id       BIGINT UNSIGNED NOT NULL,
  usuario_id      BIGINT UNSIGNED NOT NULL,
  secreto_cifrado VARBINARY(255) NOT NULL,
  confirmado      TINYINT(1) NOT NULL DEFAULT 0,
  ultimo_paso     BIGINT UNSIGNED NOT NULL DEFAULT 0,
  creado_en       DATETIME(6) NOT NULL DEFAULT (UTC_TIMESTAMP(6)),
  PRIMARY KEY (usuario_id),
  KEY ix_usuario_mfa_tenant (tenant_id),
  CONSTRAINT fk_usuario_mfa_tenant FOREIGN KEY (tenant_id) REFERENCES tenants (id),
  CONSTRAINT fk_usuario_mfa_usuario FOREIGN KEY (usuario_id) REFERENCES usuarios (id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;
