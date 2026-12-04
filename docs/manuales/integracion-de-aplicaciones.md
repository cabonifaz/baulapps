# Manual de integración de aplicaciones

## Qué es

Explica qué debe hacer una aplicación para aparecer en el baúl: responder la **consulta de acceso**
que Baúl le hace por cada persona. Está escrito para el equipo que desarrolla la aplicación.

## Quién lo usa

| Rol | Qué puede hacer |
|---|---|
| Equipo de la aplicación | Implementar la consulta de acceso y configurar las variables que entrega Baúl |
| Super administrador | Registrar la aplicación y entregar las variables |

## Pantallas

### Variables para la aplicación

- **Cómo llegar:** Plataforma → Aplicaciones → clic en la aplicación → sección **Variables para la aplicación**
- **Qué muestra:** el bloque que la aplicación copia a su configuración:

| Variable | Qué es |
|---|---|
| `BAUL_ISSUER` | Dirección pública de Baúl. Es el emisor (`iss`) de sus tokens |
| `BAUL_JWKS_URL` | Dónde están las llaves públicas con las que se verifican los tokens |
| `BAUL_CLIENT_ID` | Identificador de la aplicación. Es la audiencia (`aud`) de los tokens que recibe |
| `BAUL_CLIENT_SECRET` | Secreto de la aplicación (solo confidenciales). Se muestra una sola vez |
| `BAUL_REDIRECT_URI` | Primera dirección de retorno registrada |

## Reglas

### La consulta de acceso

Baúl llama a la **URL de consulta de acceso** registrada (por convención `/api/sso/access`):

```
POST /api/sso/access
Authorization: Bearer <token de servicio>
Accept: application/json
```

La solicitud no lleva cuerpo: todos los datos van dentro del token.

### El token de servicio

Es un JWT firmado con RS256 que vive 60 segundos. La aplicación **debe** verificar:

1. La firma, con las llaves de `BAUL_JWKS_URL` (se elige por el `kid` de la cabecera).
2. Que `iss` sea igual a `BAUL_ISSUER`.
3. Que `aud` contenga su `BAUL_CLIENT_ID`.
4. Que no haya vencido (`exp`).
5. Que `uso` sea `acceso`.

| Claim | Contenido |
|---|---|
| `sub` | Identificador de la persona en Baúl |
| `email` | Correo de la persona |
| `name` | Nombre de la persona |
| `tenant_id` | Identificador numérico de la organización |
| `tenant_codigo` | Código de la organización (el de su dirección) |
| `uso` | Siempre `acceso` |
| `prueba` | `true` solo cuando la consulta viene del botón **Probar conexión** |
| `jti` | Identificador único del token |

### La respuesta

Siempre `200` con `Content-Type: application/json` y, como máximo, 4 KB:

```json
{"acceso": true, "rol": "Administrador"}
```

```json
{"acceso": false}
```

- `acceso` es obligatorio y debe ser `true` o `false`.
- `rol` es el texto que el baúl muestra a la persona (hasta 80 caracteres).
- Busca a la persona por `email` **dentro de** la organización `tenant_id`: el mismo correo puede
  existir en dos organizaciones distintas.
- Cuando `prueba` es `true`, responde igual que siempre; basta con que el formato sea correcto.

### Lo que Baúl considera una falla

- Cualquier estado distinto de `200`, incluidas las redirecciones (no se siguen).
- Un `Content-Type` que no sea `application/json`, o un cuerpo sin el campo `acceso`.
- Tardar más de 5 segundos.
- Una dirección que resuelva a una red interna (privada, local o reservada).

Ante una falla, el baúl muestra "No pudimos consultar esta aplicación" y reintenta a los 30 segundos.

### Buenas prácticas

- Responde rápido: la consulta se hace mientras la persona espera su baúl. Baúl recuerda cada
  respuesta 3 minutos.
- Guarda las llaves de `BAUL_JWKS_URL` en caché unos minutos y vuelve a leerlas si llega un `kid` desconocido.
- Nunca escribas el token ni el secreto en los logs.
- Cuando el super administrador rote el secreto, cambia el tuyo dentro del periodo de gracia.

### Aplicación de ejemplo

En `ejemplos/app-demo` hay una aplicación mínima en Go que hace exactamente lo descrito aquí:
verifica el token y responde la consulta. Para probarla en tu máquina:

```bash
BAUL_ISSUER=http://127.0.0.1:8080 \
BAUL_JWKS_URL=http://127.0.0.1:8080/.well-known/jwks.json \
BAUL_CLIENT_ID=<el de la ficha de la app> \
APP_PUERTO=9001 \
APP_USUARIOS="ana@empresa.com=Administradora;luis@empresa.com=Consulta" \
go run ./ejemplos/app-demo
```

Regístrala en Baúl con la URL de consulta de acceso `http://127.0.0.1:9001/api/sso/access` (las
direcciones `http://` hacia la propia máquina solo se aceptan en el ambiente local).

## Guías paso a paso

- [Registrar una aplicación](../guias/aplicaciones/registrar-una-aplicacion.md)
- [Probar la conexión y activar una aplicación](../guias/aplicaciones/probar-y-activar-una-aplicacion.md)

## Preguntas frecuentes

**¿Qué pasa si mi aplicación responde 401 a la consulta?**
Baúl lo toma como una falla. Revisa que estés verificando la firma con las llaves actuales y que el
`aud` esperado sea tu `BAUL_CLIENT_ID`.

**¿Ya puedo iniciar la sesión de la persona con Baúl (OIDC)?**
Todavía no: el inicio de sesión único llega con la fase del proveedor SSO. El `client_id`, el secreto
y las direcciones de retorno que se registran hoy son los que usará.
