DROP PROCEDURE IF EXISTS sp_auditoria_listar;

-- Lista la bitácora del tenant, de lo más reciente a lo más antiguo, paginada.
CREATE PROCEDURE sp_auditoria_listar(
  IN p_tenant_id BIGINT UNSIGNED,
  IN p_pagina    INT UNSIGNED,
  IN p_tamano    INT UNSIGNED
)
BEGIN
  DECLARE v_tamano INT UNSIGNED DEFAULT LEAST(GREATEST(COALESCE(p_tamano, 25), 1), 100);
  DECLARE v_salto  INT UNSIGNED DEFAULT (GREATEST(COALESCE(p_pagina, 1), 1) - 1) * v_tamano;

  SELECT id, creado_en, COALESCE(actor_id, 0) AS actor_id, accion, entidad, entidad_id,
         COALESCE(JSON_UNQUOTE(JSON_EXTRACT(detalle, '$')), '') AS detalle, ip,
         (SELECT COUNT(*) FROM auditoria WHERE tenant_id = p_tenant_id) AS total
    FROM auditoria
   WHERE tenant_id = p_tenant_id
   ORDER BY id DESC
   LIMIT v_salto, v_tamano;
END;
