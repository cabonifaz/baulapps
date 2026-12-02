CREATE TABLE tenant_seguridad (
  tenant_id                BIGINT UNSIGNED NOT NULL,
  mfa_obligatorio          TINYINT(1) NOT NULL DEFAULT 0,
  sesion_minutos           SMALLINT UNSIGNED NOT NULL DEFAULT 480,
  clave_longitud_minima    TINYINT UNSIGNED NOT NULL DEFAULT 12,
  clave_requiere_mayuscula TINYINT(1) NOT NULL DEFAULT 1,
  clave_requiere_numero    TINYINT(1) NOT NULL DEFAULT 1,
  clave_requiere_simbolo   TINYINT(1) NOT NULL DEFAULT 0,
  max_intentos             TINYINT UNSIGNED NOT NULL DEFAULT 5,
  bloqueo_minutos          SMALLINT UNSIGNED NOT NULL DEFAULT 15,
  actualizado_en           DATETIME(6) NOT NULL DEFAULT (UTC_TIMESTAMP(6)),
  PRIMARY KEY (tenant_id),
  CONSTRAINT fk_tenant_seguridad_tenant FOREIGN KEY (tenant_id) REFERENCES tenants (id),
  CONSTRAINT ck_tenant_seguridad_sesion CHECK (sesion_minutos BETWEEN 5 AND 1440),
  CONSTRAINT ck_tenant_seguridad_longitud CHECK (clave_longitud_minima BETWEEN 12 AND 128),
  CONSTRAINT ck_tenant_seguridad_intentos CHECK (max_intentos BETWEEN 3 AND 10),
  CONSTRAINT ck_tenant_seguridad_bloqueo CHECK (bloqueo_minutos BETWEEN 1 AND 1440)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

INSERT INTO tenant_seguridad (tenant_id) SELECT id FROM tenants;
