CREATE TABLE usuario_campos (
  tenant_id  BIGINT UNSIGNED NOT NULL,
  usuario_id BIGINT UNSIGNED NOT NULL,
  campo_id   BIGINT UNSIGNED NOT NULL,
  valor      VARCHAR(500) NOT NULL,
  PRIMARY KEY (usuario_id, campo_id),
  KEY ix_usuario_campos_tenant (tenant_id),
  CONSTRAINT fk_usuario_campos_tenant FOREIGN KEY (tenant_id) REFERENCES tenants (id),
  CONSTRAINT fk_usuario_campos_usuario FOREIGN KEY (usuario_id) REFERENCES usuarios (id) ON DELETE CASCADE,
  CONSTRAINT fk_usuario_campos_campo FOREIGN KEY (campo_id) REFERENCES campos_personalizados (id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;
