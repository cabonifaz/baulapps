DROP PROCEDURE IF EXISTS sp_llave_firma_publicas;

-- Devuelve la parte pública de las llaves que aún pueden verificar tokens.
-- Solo desde el tenant de plataforma.
CREATE PROCEDURE sp_llave_firma_publicas(
  IN p_tenant_id BIGINT UNSIGNED
)
BEGIN
  IF p_tenant_id IS NULL OR p_tenant_id <> 1 THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'NO_AUTORIZADO';
  END IF;

  SELECT kid, publica FROM llaves_firma WHERE estado IN ('activa', 'anterior') ORDER BY id DESC LIMIT 10;
END;
