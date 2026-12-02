DROP PROCEDURE IF EXISTS sp_tenant_seguridad_obtener;

-- Devuelve la política de seguridad del tenant: cero o una fila.
CREATE PROCEDURE sp_tenant_seguridad_obtener(
  IN p_tenant_id BIGINT UNSIGNED
)
BEGIN
  SELECT mfa_obligatorio, sesion_minutos, clave_longitud_minima, clave_requiere_mayuscula,
         clave_requiere_numero, clave_requiere_simbolo, max_intentos, bloqueo_minutos
    FROM tenant_seguridad
   WHERE tenant_id = p_tenant_id;
END;
