DROP PROCEDURE IF EXISTS sp_tenant_marca_publicar;

-- Publica el borrador de la marca: colores, texto e imágenes pasan a ser lo que ven los usuarios.
CREATE PROCEDURE sp_tenant_marca_publicar(
  IN p_tenant_id BIGINT UNSIGNED,
  IN p_actor_id  BIGINT UNSIGNED,
  IN p_ip        VARCHAR(45),
  IN p_solicitud VARCHAR(32)
)
BEGIN
  DECLARE v_antes   JSON;
  DECLARE v_despues JSON;

  DECLARE EXIT HANDLER FOR SQLEXCEPTION
  BEGIN
    ROLLBACK;
    RESIGNAL;
  END;

  START TRANSACTION;
  SELECT JSON_OBJECT('color_primario', color_primario, 'color_secundario', color_secundario,
                     'color_acento', color_acento, 'texto_login', texto_login, 'version', version)
    INTO v_antes
    FROM tenant_marca WHERE tenant_id = p_tenant_id AND estado = 'publicada' FOR UPDATE;
  SELECT JSON_OBJECT('color_primario', color_primario, 'color_secundario', color_secundario,
                     'color_acento', color_acento, 'texto_login', texto_login)
    INTO v_despues
    FROM tenant_marca WHERE tenant_id = p_tenant_id AND estado = 'borrador' FOR UPDATE;
  IF v_antes IS NULL OR v_despues IS NULL THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'TENANT_NO_ENCONTRADO';
  END IF;

  UPDATE tenant_marca p
    JOIN tenant_marca b ON b.tenant_id = p.tenant_id AND b.estado = 'borrador'
     SET p.color_primario = b.color_primario, p.color_secundario = b.color_secundario,
         p.color_acento = b.color_acento, p.texto_login = b.texto_login,
         p.version = p.version + 1, p.actualizado_en = UTC_TIMESTAMP(6)
   WHERE p.tenant_id = p_tenant_id AND p.estado = 'publicada';

  DELETE FROM tenant_imagenes WHERE tenant_id = p_tenant_id AND estado = 'publicada';
  INSERT INTO tenant_imagenes (tenant_id, tipo, estado, contenido, mime, sha256, ancho, alto)
  SELECT tenant_id, tipo, 'publicada', contenido, mime, sha256, ancho, alto
    FROM tenant_imagenes WHERE tenant_id = p_tenant_id AND estado = 'borrador';

  CALL sp_auditoria_registrar(p_tenant_id, p_actor_id, p_ip, p_solicitud, 'marca.publicar', 'marca',
    p_tenant_id, JSON_OBJECT('antes', v_antes, 'despues', v_despues));
  COMMIT;
END;
