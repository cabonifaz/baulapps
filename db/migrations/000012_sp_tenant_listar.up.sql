DROP PROCEDURE IF EXISTS sp_tenant_listar;

-- Lista todos los tenants, paginados. Solo desde el tenant de plataforma (id 1).
CREATE PROCEDURE sp_tenant_listar(
  IN p_tenant_id BIGINT UNSIGNED,
  IN p_busqueda  VARCHAR(120),
  IN p_pagina    INT UNSIGNED,
  IN p_tamano    INT UNSIGNED
)
BEGIN
  DECLARE v_tamano   INT UNSIGNED DEFAULT LEAST(GREATEST(COALESCE(p_tamano, 25), 1), 100);
  DECLARE v_salto    INT UNSIGNED DEFAULT (GREATEST(COALESCE(p_pagina, 1), 1) - 1) * v_tamano;
  DECLARE v_busqueda VARCHAR(120) DEFAULT TRIM(COALESCE(p_busqueda, ''));

  IF p_tenant_id IS NULL OR p_tenant_id <> 1 THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'NO_AUTORIZADO';
  END IF;

  SELECT id, codigo, nombre, razon_social, COALESCE(ruc, '') AS ruc, estado, creado_en,
         COUNT(*) OVER () AS total
    FROM tenants
   WHERE v_busqueda = ''
      OR INSTR(nombre, v_busqueda) > 0
      OR INSTR(CONVERT(codigo USING utf8mb4), v_busqueda) > 0
   ORDER BY nombre, id
   LIMIT v_salto, v_tamano;
END;
