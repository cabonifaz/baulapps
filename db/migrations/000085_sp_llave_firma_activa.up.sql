DROP PROCEDURE IF EXISTS sp_llave_firma_activa;

-- Devuelve la llave con la que se firma (parte privada cifrada): cero o una fila.
-- Solo desde el tenant de plataforma.
CREATE PROCEDURE sp_llave_firma_activa(
  IN p_tenant_id BIGINT UNSIGNED
)
BEGIN
  IF p_tenant_id IS NULL OR p_tenant_id <> 1 THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'NO_AUTORIZADO';
  END IF;

  SELECT kid, algoritmo, privada_cifrada FROM llaves_firma WHERE estado = 'activa';
END;
