DROP PROCEDURE IF EXISTS sp_login_buscar;

-- Devuelve lo que la aplicación necesita para verificar una contraseña: cero o una fila.
-- La verificación argon2id se hace en la aplicación; aquí nunca llega la contraseña.
CREATE PROCEDURE sp_login_buscar(
  IN p_tenant_id BIGINT UNSIGNED,
  IN p_correo    VARCHAR(512)
)
BEGIN
  SELECT u.id, COALESCE(u.hash_clave, '') AS hash_clave,
         (u.estado = 'activo'
           AND (u.bloqueado_hasta IS NULL OR u.bloqueado_hasta <= UTC_TIMESTAMP(6))) AS puede_ingresar
    FROM usuarios u
   WHERE u.tenant_id = p_tenant_id
     AND u.correo = LOWER(TRIM(COALESCE(p_correo, '')));
END;
