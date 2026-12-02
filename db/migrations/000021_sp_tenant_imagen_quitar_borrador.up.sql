DROP PROCEDURE IF EXISTS sp_tenant_imagen_quitar_borrador;

-- Quita una imagen del borrador de la marca. Al publicar, también desaparece de lo publicado.
CREATE PROCEDURE sp_tenant_imagen_quitar_borrador(
  IN p_tenant_id BIGINT UNSIGNED,
  IN p_actor_id  BIGINT UNSIGNED,
  IN p_ip        VARCHAR(45),
  IN p_solicitud VARCHAR(32),
  IN p_tipo      VARCHAR(16)
)
BEGIN
  DECLARE EXIT HANDLER FOR SQLEXCEPTION
  BEGIN
    ROLLBACK;
    RESIGNAL;
  END;

  IF p_tipo IS NULL OR p_tipo NOT IN ('logo', 'icono', 'favicon') THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'IMAGEN_TIPO_INVALIDO';
  END IF;

  START TRANSACTION;
  DELETE FROM tenant_imagenes WHERE tenant_id = p_tenant_id AND tipo = p_tipo AND estado = 'borrador';
  CALL sp_auditoria_registrar(p_tenant_id, p_actor_id, p_ip, p_solicitud, 'marca.imagen.quitar_borrador',
    'marca', p_tenant_id, JSON_OBJECT('tipo', p_tipo));
  COMMIT;
END;
