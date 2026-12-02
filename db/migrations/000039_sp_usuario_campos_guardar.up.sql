DROP PROCEDURE IF EXISTS sp_usuario_campos_guardar;

-- Valida y guarda los valores de los campos personalizados de un usuario.
-- p_campos es un objeto JSON {"clave": "valor"}. Lo llaman sp_usuario_crear y
-- sp_usuario_actualizar dentro de su transacción; por eso no abre una propia.
CREATE PROCEDURE sp_usuario_campos_guardar(
  IN p_tenant_id  BIGINT UNSIGNED,
  IN p_usuario_id BIGINT UNSIGNED,
  IN p_campos     JSON
)
BEGIN
  DECLARE v_campos JSON DEFAULT COALESCE(p_campos, JSON_OBJECT());

  IF JSON_TYPE(v_campos) <> 'OBJECT' THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'USUARIO_CAMPOS_INVALIDOS';
  END IF;
  IF NOT EXISTS (SELECT 1 FROM usuarios WHERE id = p_usuario_id AND tenant_id = p_tenant_id) THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'USUARIO_NO_ENCONTRADO';
  END IF;

  IF EXISTS (
    SELECT 1 FROM campos_personalizados c
     WHERE c.tenant_id = p_tenant_id AND c.activo = 1 AND c.obligatorio = 1
       AND TRIM(COALESCE(JSON_UNQUOTE(JSON_EXTRACT(v_campos, CONCAT('$."', c.clave, '"'))), '')) = ''
  ) THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'USUARIO_CAMPO_OBLIGATORIO';
  END IF;

  IF EXISTS (
    SELECT 1 FROM (
      SELECT c.tipo, c.opciones,
             TRIM(COALESCE(JSON_UNQUOTE(JSON_EXTRACT(v_campos, CONCAT('$."', c.clave, '"'))), '')) AS valor
        FROM campos_personalizados c
       WHERE c.tenant_id = p_tenant_id AND c.activo = 1
    ) x
     WHERE x.valor <> ''
       AND (CHAR_LENGTH(x.valor) > 500
         OR (x.tipo = 'numero' AND NOT REGEXP_LIKE(x.valor, '^-?[0-9]{1,15}([.][0-9]{1,6})?$'))
         OR (x.tipo = 'fecha' AND (NOT REGEXP_LIKE(x.valor, '^[0-9]{4}-[0-9]{2}-[0-9]{2}$')
                                   OR STR_TO_DATE(x.valor, '%Y-%m-%d') IS NULL))
         OR (x.tipo = 'lista' AND NOT JSON_CONTAINS(x.opciones, JSON_QUOTE(x.valor))))
  ) THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'USUARIO_CAMPO_INVALIDO';
  END IF;

  DELETE uc FROM usuario_campos uc
    JOIN campos_personalizados c ON c.id = uc.campo_id AND c.tenant_id = uc.tenant_id
   WHERE uc.usuario_id = p_usuario_id AND uc.tenant_id = p_tenant_id AND c.activo = 1;

  INSERT INTO usuario_campos (tenant_id, usuario_id, campo_id, valor)
  SELECT p_tenant_id, p_usuario_id, x.id, x.valor
    FROM (
      SELECT c.id,
             TRIM(COALESCE(JSON_UNQUOTE(JSON_EXTRACT(v_campos, CONCAT('$."', c.clave, '"'))), '')) AS valor
        FROM campos_personalizados c
       WHERE c.tenant_id = p_tenant_id AND c.activo = 1
    ) x
   WHERE x.valor <> '';
END;
