CREATE TABLE tenants (
  id             BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  codigo         VARCHAR(32) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  nombre         VARCHAR(120) NOT NULL,
  razon_social   VARCHAR(200) NOT NULL DEFAULT '',
  ruc            CHAR(11) CHARACTER SET ascii COLLATE ascii_bin NULL,
  estado         ENUM('activo','suspendido') NOT NULL DEFAULT 'activo',
  creado_en      DATETIME(6) NOT NULL DEFAULT (UTC_TIMESTAMP(6)),
  actualizado_en DATETIME(6) NOT NULL DEFAULT (UTC_TIMESTAMP(6)),
  PRIMARY KEY (id),
  UNIQUE KEY uq_tenants_codigo (codigo),
  UNIQUE KEY uq_tenants_ruc (ruc)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- Tenant reservado de la plataforma: aquí viven los super administradores.
INSERT INTO tenants (id, codigo, nombre, razon_social) VALUES (1, 'plataforma', 'Plataforma Baúl', '');
