DROP PROCEDURE IF EXISTS sp_llave_firma_crear;

-- Guarda una llave de firma como activa, salvo que ya exista una (otra instancia pudo
-- crearla al mismo tiempo). Solo desde el tenant de plataforma.
CREATE PROCEDURE sp_llave_firma_crear(
  IN p_tenant_id       BIGINT UNSIGNED,
  IN p_actor_id        BIGINT UNSIGNED,
  IN p_ip              VARCHAR(45),
  IN p_solicitud       VARCHAR(32),
  IN p_kid             VARCHAR(64),
  IN p_algoritmo       VARCHAR(16),
  IN p_publica         VARCHAR(4000),
  IN p_privada_cifrada VARBINARY(8192)
)
BEGIN
  DECLARE EXIT HANDLER FOR SQLEXCEPTION
  BEGIN
    ROLLBACK;
    RESIGNAL;
  END;

  IF p_tenant_id IS NULL OR p_tenant_id <> 1 THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'NO_AUTORIZADO';
  END IF;
  IF NOT REGEXP_LIKE(COALESCE(p_kid, ''), '^[0-9a-f]{32}$', 'c')
     OR COALESCE(p_algoritmo, '') <> 'RS256'
     OR CHAR_LENGTH(COALESCE(p_publica, '')) NOT BETWEEN 50 AND 2000
     OR OCTET_LENGTH(COALESCE(p_privada_cifrada, '')) NOT BETWEEN 100 AND 4096 THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'LLAVE_INVALIDA';
  END IF;

  START TRANSACTION;
  INSERT IGNORE INTO llaves_firma (kid, algoritmo, publica, privada_cifrada)
  VALUES (p_kid, p_algoritmo, p_publica, p_privada_cifrada);
  IF ROW_COUNT() > 0 THEN
    CALL sp_auditoria_registrar(p_tenant_id, p_actor_id, p_ip, p_solicitud, 'llave.crear', 'llave', p_kid,
      JSON_OBJECT('algoritmo', p_algoritmo));
    CALL sp_evento_seguridad_registrar(p_tenant_id, p_actor_id, p_ip, p_solicitud, 'llave_creada', p_kid);
  END IF;
  COMMIT;
END;
