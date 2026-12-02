DROP PROCEDURE IF EXISTS sp_usuario_listar;

-- Lista los usuarios del tenant, paginados, con búsqueda por nombre o correo.
CREATE PROCEDURE sp_usuario_listar(
  IN p_tenant_id BIGINT UNSIGNED,
  IN p_busqueda  VARCHAR(120),
  IN p_pagina    INT UNSIGNED,
  IN p_tamano    INT UNSIGNED
)
BEGIN
  DECLARE v_tamano   INT UNSIGNED DEFAULT LEAST(GREATEST(COALESCE(p_tamano, 25), 1), 100);
  DECLARE v_salto    INT UNSIGNED DEFAULT (GREATEST(COALESCE(p_pagina, 1), 1) - 1) * v_tamano;
  DECLARE v_busqueda VARCHAR(120) DEFAULT TRIM(COALESCE(p_busqueda, ''));

  SELECT u.id, u.correo, u.nombre, u.rol, u.estado,
         (u.bloqueado_hasta IS NOT NULL AND u.bloqueado_hasta > UTC_TIMESTAMP(6)) AS bloqueado,
         (u.hash_clave IS NOT NULL) AS tiene_clave,
         EXISTS (SELECT 1 FROM usuario_mfa m WHERE m.usuario_id = u.id AND m.confirmado = 1) AS mfa_activo,
         COUNT(*) OVER () AS total
    FROM usuarios u
   WHERE u.tenant_id = p_tenant_id
     AND (v_busqueda = '' OR INSTR(u.nombre, v_busqueda) > 0 OR INSTR(u.correo, v_busqueda) > 0)
   ORDER BY u.nombre, u.id
   LIMIT v_salto, v_tamano;
END;
