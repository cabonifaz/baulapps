DROP PROCEDURE IF EXISTS sp_campo_personalizado_listar;

-- Lista los campos personalizados del tenant (máximo 30 por tenant), en su orden de presentación.
CREATE PROCEDURE sp_campo_personalizado_listar(
  IN p_tenant_id BIGINT UNSIGNED
)
BEGIN
  SELECT id, clave, etiqueta, tipo, COALESCE(JSON_UNQUOTE(JSON_EXTRACT(opciones, '$')), '[]') AS opciones,
         obligatorio, orden, activo
    FROM campos_personalizados
   WHERE tenant_id = p_tenant_id
   ORDER BY orden, id
   LIMIT 30;
END;
