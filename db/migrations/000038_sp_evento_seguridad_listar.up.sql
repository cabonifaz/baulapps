DROP PROCEDURE IF EXISTS sp_evento_seguridad_listar;

-- Lista los eventos de seguridad del tenant, del más reciente al más antiguo, paginados.
CREATE PROCEDURE sp_evento_seguridad_listar(
  IN p_tenant_id BIGINT UNSIGNED,
  IN p_pagina    INT UNSIGNED,
  IN p_tamano    INT UNSIGNED
)
BEGIN
  DECLARE v_tamano INT UNSIGNED DEFAULT LEAST(GREATEST(COALESCE(p_tamano, 25), 1), 100);
  DECLARE v_salto  INT UNSIGNED DEFAULT (GREATEST(COALESCE(p_pagina, 1), 1) - 1) * v_tamano;

  SELECT e.id, e.creado_en, COALESCE(u.correo, '') AS correo, e.evento, e.detalle, e.ip,
         (SELECT COUNT(*) FROM eventos_seguridad WHERE tenant_id = p_tenant_id) AS total
    FROM eventos_seguridad e
    LEFT JOIN usuarios u ON u.id = e.usuario_id AND u.tenant_id = e.tenant_id
   WHERE e.tenant_id = p_tenant_id
   ORDER BY e.id DESC
   LIMIT v_salto, v_tamano;
END;
