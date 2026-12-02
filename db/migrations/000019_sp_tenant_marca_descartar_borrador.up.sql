DROP PROCEDURE IF EXISTS sp_tenant_marca_descartar_borrador;

-- Descarta el borrador de la marca: vuelve a ser una copia exacta de lo publicado.
CREATE PROCEDURE sp_tenant_marca_descartar_borrador(
  IN p_tenant_id BIGINT UNSIGNED,
  IN p_actor_id  BIGINT UNSIGNED,
  IN p_ip        VARCHAR(45),
  IN p_solicitud VARCHAR(32)
)
BEGIN
  DECLARE EXIT HANDLER FOR SQLEXCEPTION
  BEGIN
    ROLLBACK;
    RESIGNAL;
  END;

  START TRANSACTION;
  IF NOT EXISTS (SELECT 1 FROM tenant_marca WHERE tenant_id = p_tenant_id AND estado = 'borrador' FOR UPDATE) THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'TENANT_NO_ENCONTRADO';
  END IF;

  UPDATE tenant_marca b
    JOIN tenant_marca p ON p.tenant_id = b.tenant_id AND p.estado = 'publicada'
     SET b.color_primario = p.color_primario, b.color_secundario = p.color_secundario,
         b.color_acento = p.color_acento, b.texto_login = p.texto_login,
         b.actualizado_en = UTC_TIMESTAMP(6)
   WHERE b.tenant_id = p_tenant_id AND b.estado = 'borrador';

  DELETE FROM tenant_imagenes WHERE tenant_id = p_tenant_id AND estado = 'borrador';
  INSERT INTO tenant_imagenes (tenant_id, tipo, estado, contenido, mime, sha256, ancho, alto)
  SELECT tenant_id, tipo, 'borrador', contenido, mime, sha256, ancho, alto
    FROM tenant_imagenes WHERE tenant_id = p_tenant_id AND estado = 'publicada';

  CALL sp_auditoria_registrar(p_tenant_id, p_actor_id, p_ip, p_solicitud, 'marca.descartar_borrador',
    'marca', p_tenant_id, NULL);
  COMMIT;
END;
