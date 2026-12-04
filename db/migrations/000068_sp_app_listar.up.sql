DROP PROCEDURE IF EXISTS sp_app_listar;

-- Lista las apps registradas, paginadas. Solo desde el tenant de plataforma.
CREATE PROCEDURE sp_app_listar(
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

  SELECT a.id, a.nombre, a.tipo, a.estado, a.probada_en IS NOT NULL AS probada,
         (SELECT COUNT(*) FROM tenant_apps ta WHERE ta.app_id = a.id) AS tenants,
         COUNT(*) OVER () AS total
    FROM apps a
   WHERE v_busqueda = '' OR INSTR(a.nombre, v_busqueda) > 0
   ORDER BY a.nombre, a.id
   LIMIT v_salto, v_tamano;
END;
