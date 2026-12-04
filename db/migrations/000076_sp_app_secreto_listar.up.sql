DROP PROCEDURE IF EXISTS sp_app_secreto_listar;

-- Lista los últimos secretos de una app con su situación. Nunca devuelve el hash.
-- Solo desde el tenant de plataforma.
CREATE PROCEDURE sp_app_secreto_listar(
  IN p_tenant_id BIGINT UNSIGNED,
  IN p_app_id    BIGINT UNSIGNED
)
BEGIN
  DECLARE v_ahora DATETIME(6) DEFAULT UTC_TIMESTAMP(6);

  IF p_tenant_id IS NULL OR p_tenant_id <> 1 THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'NO_AUTORIZADO';
  END IF;

  SELECT id, creado_en, COALESCE(expira_en, creado_en) AS expira_en,
         CASE
           WHEN revocado_en IS NOT NULL THEN 'revocado'
           WHEN expira_en IS NULL THEN 'vigente'
           WHEN expira_en > v_ahora THEN 'en_gracia'
           ELSE 'vencido'
         END AS situacion
    FROM app_secretos
   WHERE app_id = p_app_id
   ORDER BY id DESC
   LIMIT 20;
END;
