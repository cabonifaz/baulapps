-- Solo se guarda el sha256 del identificador de sesión: una copia de la tabla no permite suplantar a nadie.
CREATE TABLE sesiones (
  id_hash        CHAR(64) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  tenant_id      BIGINT UNSIGNED NOT NULL,
  usuario_id     BIGINT UNSIGNED NOT NULL,
  mfa_verificado TINYINT(1) NOT NULL DEFAULT 0,
  ip             VARCHAR(45) NOT NULL DEFAULT '',
  agente         VARCHAR(255) NOT NULL DEFAULT '',
  creado_en      DATETIME(6) NOT NULL DEFAULT (UTC_TIMESTAMP(6)),
  expira_en      DATETIME(6) NOT NULL,
  PRIMARY KEY (id_hash),
  KEY ix_sesiones_usuario (usuario_id),
  KEY ix_sesiones_expira (expira_en),
  CONSTRAINT fk_sesiones_tenant FOREIGN KEY (tenant_id) REFERENCES tenants (id),
  CONSTRAINT fk_sesiones_usuario FOREIGN KEY (usuario_id) REFERENCES usuarios (id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;
