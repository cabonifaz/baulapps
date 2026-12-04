# Manual de operación

## Qué es

Reúne lo necesario para poner en marcha Baúl y mantenerlo funcionando: despliegue, base de datos,
migraciones y revisión del estado del servicio.

## Quién lo usa

| Rol | Qué puede hacer |
|---|---|
| Equipo técnico | Desplegar, aplicar migraciones, revisar el estado y los registros |

## Piezas del sistema

- **Monolito:** un solo programa (`baul`) que atiende las pantallas, el inicio de sesión y, más adelante, el inicio de sesión único para otras apps.
- **MySQL:** una base por ambiente (`baul_staging`, `baul_preprod`, `baul_prod`). Cada base tiene un
  usuario para migraciones y otro, más limitado, para el programa.

## Comandos del programa

| Comando | Qué hace |
|---|---|
| `baul migrar` | Aplica los cambios pendientes de base de datos |
| `baul servir` | Inicia el servidor web |
| `baul arrancar` | Aplica los cambios pendientes y luego inicia el servidor (lo usa el despliegue) |
| `baul crear-superadmin` | Crea el primer super administrador y muestra su código de acceso |

## Direcciones útiles

| Dirección | Qué muestra |
|---|---|
| `/salud` | `ok` si el servidor y la base de datos responden |
| `/t/{codigo}/` | La entrada de un tenant, por ejemplo `/t/plataforma/` |
| `https://{codigo}.{dominio}/` | La entrada de un tenant por subdominio, cuando hay dominio configurado |

## Reglas

- Los cambios de base de datos se hacen solo con migraciones; nunca a mano en el servidor.
- El programa se conecta con un usuario que solo puede ejecutar procedimientos almacenados.
- Si un tenant está suspendido, sus direcciones responden "Acceso no permitido". El cambio puede
  tardar hasta 30 segundos en notarse.
- Cada página de error muestra un **Código de referencia**. Con ese código se ubica el detalle en los
  registros del servidor (campo `id`).
- Cada dirección IP tiene un límite de solicitudes por segundo. Al superarlo aparece
  "Demasiadas solicitudes".
- Los intentos de ingreso tienen un límite propio y más estricto por dirección IP (`BAUL_LIMITE_ACCESO_POR_MINUTO`).
- `BAUL_LLAVE_MAESTRA` cifra los secretos guardados en la base (la verificación en dos pasos). Es
  obligatoria, distinta en cada ambiente y vive solo en las variables del ambiente. Si se pierde o se
  cambia, todos los usuarios deben volver a configurar su verificación en dos pasos.
  También cifra la llave con la que Baúl firma sus tokens: si cambia, el programa no podrá abrirla.
- `BAUL_URL_PUBLICA` es la dirección con la que el mundo llega a Baúl (por ejemplo
  `https://baul.ejemplo.com`, sin barra final). Es obligatoria fuera de local y debe usar https. Las
  aplicaciones la reciben como emisor de los tokens; cambiarla obliga a actualizar su configuración.
- Las llaves públicas de firma se publican en `/.well-known/jwks.json`. La primera llave se crea sola
  la primera vez que hace falta.
- Baúl hace solicitudes salientes solo hacia la URL de consulta de acceso de cada aplicación, por
  https, sin seguir redirecciones y nunca hacia redes internas.
- Las sesiones se guardan en MySQL; reiniciar el programa no cierra la sesión de nadie.
- Con `BAUL_ENTORNO=local` el programa solo atiende en esta máquina (`127.0.0.1`).

## Guías paso a paso

- [Desplegar en Railway](../guias/operacion/desplegar-en-railway.md)
- [Aplicar migraciones](../guias/operacion/aplicar-migraciones.md)
- [Crear el primer super administrador](../guias/operacion/crear-el-primer-super-administrador.md)

## Preguntas frecuentes

**El despliegue falla al iniciar.**
Revisa los registros del servicio. Lo más común es una variable `DB_DSN` o `DB_DSN_MIGRACION` mal
escrita, o que el servidor MySQL no acepte la conexión.

**`/salud` responde "no disponible".**
El servidor no logra hablar con MySQL. Verifica que la base esté encendida y que las credenciales sigan vigentes.
