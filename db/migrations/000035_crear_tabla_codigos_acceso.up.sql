-- Códigos de un solo uso para activar una cuenta o recuperar la contraseña. Solo se guarda su sha256.
CREATE TABLE codigos_acceso (
  usuario_id  BIGINT UNSIGNED NOT NULL,
  tenant_id   BIGINT UNSIGNED NOT NULL,
  codigo_hash CHAR(64) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  intentos    TINYINT UNSIGNED NOT NULL DEFAULT 0,
  creado_en   DATETIME(6) NOT NULL DEFAULT (UTC_TIMESTAMP(6)),
  expira_en   DATETIME(6) NOT NULL,
  PRIMARY KEY (usuario_id),
  KEY ix_codigos_acceso_tenant (tenant_id),
  CONSTRAINT fk_codigos_acceso_tenant FOREIGN KEY (tenant_id) REFERENCES tenants (id),
  CONSTRAINT fk_codigos_acceso_usuario FOREIGN KEY (usuario_id) REFERENCES usuarios (id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;
