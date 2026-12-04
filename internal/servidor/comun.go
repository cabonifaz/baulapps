package servidor

import (
	"errors"
	"log/slog"
	"net/http"
	"net/url"
	"strconv"
	"unicode/utf8"

	"github.com/cabonifaz/baulapps/internal/auditoria"
	"github.com/cabonifaz/baulapps/internal/bd"
	"github.com/cabonifaz/baulapps/internal/middleware"
)

const tamanoPagina = 25

// avisos son los mensajes de éxito que puede mostrar una pantalla tras redirigir.
// La URL solo lleva la clave; el texto nunca viene del usuario.
var avisos = map[string]string{ // #nosec G101 -- textos de pantalla, no credenciales
	"guardado":   "Los cambios se guardaron.",
	"creado":     "Se creó correctamente.",
	"eliminado":  "Se eliminó correctamente.",
	"suspendido": "El tenant quedó suspendido.",
	"activado":   "El tenant quedó activo.",
	"borrador":   "El borrador se guardó. Revisa la vista previa antes de publicar.",
	"publicado":  "La marca se publicó. Ya es visible para todos.",
	"descartado": "El borrador se descartó.",
	"imagen":     "La imagen se guardó en el borrador.",
	"sin-imagen": "La imagen se quitó del borrador.",

	"salio":            "Cerraste tu sesión.",
	"clave-definida":   "Tu contraseña quedó definida. Ya puedes ingresar.",
	"clave-cambiada":   "Tu contraseña se cambió. Las demás sesiones abiertas se cerraron.",
	"mfa-activo":       "La verificación en dos pasos quedó activa.",
	"mfa-restablecido": "Se quitó la verificación en dos pasos del usuario y se cerraron sus sesiones.",
	"usuario-creado":   "El usuario se creó. Genera su código de acceso para que defina su contraseña.",

	"app-creada":        "La aplicación se registró. Prueba la conexión antes de activarla.",
	"icono":             "El ícono se guardó.",
	"prueba-ok":         "La prueba de conexión fue exitosa. Ya puedes activar la aplicación.",
	"app-activa":        "La aplicación quedó activa.",
	"app-inactiva":      "La aplicación quedó inactiva: ya no aparece en ningún baúl.",
	"secreto-revocado":  "El secreto se revocó. Dejó de funcionar de inmediato.",
	"tenant-habilitado": "La aplicación quedó habilitada para el tenant.",
	"tenant-quitado":    "Se quitó la aplicación del tenant.",
}

// mensajesNegocio traduce los códigos de los stored procedures a texto para el usuario.
// Son textos de pantalla, no credenciales.
var mensajesNegocio = map[string]string{ // #nosec G101
	"NO_AUTORIZADO":                "No tienes permiso para hacer esta operación.",
	"TENANT_NO_ENCONTRADO":         "El tenant no existe.",
	"TENANT_CODIGO_INVALIDO":       "El código solo admite minúsculas, números y guiones (de 1 a 32 caracteres), sin guion al inicio ni al final.",
	"TENANT_CODIGO_RESERVADO":      "Ese código está reservado. Elige otro.",
	"TENANT_CODIGO_DUPLICADO":      "Ya existe un tenant con ese código.",
	"TENANT_NOMBRE_INVALIDO":       "El nombre debe tener entre 2 y 120 caracteres.",
	"TENANT_RAZON_SOCIAL_INVALIDA": "La razón social no puede superar los 200 caracteres.",
	"TENANT_RUC_INVALIDO":          "El RUC debe tener 11 dígitos.",
	"TENANT_RUC_DUPLICADO":         "Ya existe un tenant con ese RUC.",
	"TENANT_ESTADO_INVALIDO":       "El estado indicado no es válido.",
	"TENANT_PLATAFORMA_PROTEGIDO":  "El tenant de la plataforma no se puede suspender.",
	"MARCA_COLOR_INVALIDO":         "Los colores deben tener el formato #RRGGBB.",
	"MARCA_TEXTO_LOGIN_INVALIDO":   "El texto de login no puede superar los 500 caracteres.",
	"MARCA_CONTRASTE_PRIMARIO":     "El color primario no se lee bien sobre fondo blanco. Elige uno más oscuro (contraste mínimo 4.5:1).",
	"MARCA_CONTRASTE_SECUNDARIO":   "El color secundario se confunde con el fondo blanco. Elige uno más oscuro (contraste mínimo 3:1).",
	"MARCA_CONTRASTE_ACENTO":       "El color de acento se confunde con el fondo blanco. Elige uno más oscuro (contraste mínimo 3:1).",
	"IMAGEN_TIPO_INVALIDO":         "El tipo de imagen no es válido.",
	"IMAGEN_PESO_INVALIDO":         "La imagen debe pesar como máximo 512 KB.",
	"IMAGEN_FORMATO_INVALIDO":      "Solo se aceptan imágenes PNG, JPG o WebP.",
	"IMAGEN_HUELLA_INVALIDA":       "No se pudo verificar la imagen. Vuelve a subirla.",
	"IMAGEN_DIMENSIONES_INVALIDAS": "La imagen debe medir como máximo 1024 × 1024 píxeles.",
	"IMAGEN_DEBE_SER_CUADRADA":     "El ícono y el favicon deben ser cuadrados.",
	"PREFERENCIAS_ZONA_INVALIDA":   "La zona horaria no existe. Usa un nombre como America/Lima.",
	"PREFERENCIAS_IDIOMA_INVALIDO": "El idioma indicado no está disponible.",
	"SEGURIDAD_SESION_INVALIDA":    "La duración de la sesión debe estar entre 5 y 1440 minutos.",
	"SEGURIDAD_LONGITUD_INVALIDA":  "La longitud mínima de la contraseña debe estar entre 12 y 128.",
	"SEGURIDAD_INTENTOS_INVALIDOS": "Los intentos permitidos deben estar entre 3 y 10.",
	"SEGURIDAD_BLOQUEO_INVALIDO":   "El tiempo de bloqueo debe estar entre 1 y 1440 minutos.",
	"CAMPO_NO_ENCONTRADO":          "El campo no existe.",
	"CAMPO_CLAVE_INVALIDA":         "La clave debe empezar con una letra minúscula y usar solo minúsculas, números y guion bajo (máximo 40).",
	"CAMPO_CLAVE_DUPLICADA":        "Ya existe un campo con esa clave.",
	"CAMPO_ETIQUETA_INVALIDA":      "La etiqueta debe tener entre 1 y 80 caracteres.",
	"CAMPO_TIPO_INVALIDO":          "El tipo de campo no es válido.",
	"CAMPO_ORDEN_INVALIDO":         "El orden debe estar entre 0 y 1000.",
	"CAMPO_OPCIONES_INVALIDAS":     "Un campo de tipo lista necesita entre 1 y 50 opciones, de hasta 80 caracteres cada una.",
	"CAMPO_LIMITE_ALCANZADO":       "Se alcanzó el máximo de 30 campos personalizados.",

	"USUARIO_NO_ENCONTRADO":           "El usuario no existe o está inactivo.",
	"USUARIO_CORREO_INVALIDO":         "Escribe un correo válido, por ejemplo nombre@empresa.com.",
	"USUARIO_CORREO_DUPLICADO":        "Ya existe un usuario con ese correo.",
	"USUARIO_NOMBRE_INVALIDO":         "El nombre debe tener entre 2 y 120 caracteres.",
	"USUARIO_ROL_INVALIDO":            "El rol indicado no es válido.",
	"USUARIO_ESTADO_INVALIDO":         "El estado indicado no es válido.",
	"USUARIO_CAMPOS_INVALIDOS":        "No se pudieron leer los campos personalizados.",
	"USUARIO_CAMPO_OBLIGATORIO":       "Completa todos los campos obligatorios.",
	"USUARIO_CAMPO_INVALIDO":          "Revisa los campos personalizados: hay un valor con formato incorrecto.",
	"USUARIO_NO_PUEDE_DEGRADARSE":     "No puedes cambiar tu propio rol ni desactivarte. Pídeselo a otro administrador.",
	"USUARIO_ULTIMO_ADMINISTRADOR":    "Debe quedar al menos un administrador activo.",
	"SUPER_ADMIN_YA_EXISTE":           "Ya existe un super administrador. Los demás se crean desde la pantalla Usuarios.",
	"CODIGO_ACCESO_INVALIDO":          "El código de acceso no es válido.",
	"CODIGO_ACCESO_VIGENCIA_INVALIDA": "La vigencia del código no es válida.",
	"CLAVE_HASH_INVALIDO":             "No se pudo guardar la contraseña. Vuelve a intentarlo.",
	"CLAVE_NO_COINCIDE":               "Las dos contraseñas no coinciden.",
	"CLAVE_MUY_CORTA":                 "La contraseña es más corta que el mínimo exigido.",
	"CLAVE_MUY_LARGA":                 "La contraseña no puede superar los 128 caracteres.",
	"CLAVE_SIN_MAYUSCULA":             "La contraseña debe incluir al menos una mayúscula.",
	"CLAVE_SIN_NUMERO":                "La contraseña debe incluir al menos un número.",
	"CLAVE_SIN_SIMBOLO":               "La contraseña debe incluir al menos un símbolo.",
	"SESION_INVALIDA":                 "Tu sesión ya no es válida. Vuelve a ingresar.",
	"LOGIN_NO_PERMITIDO":              "Correo o contraseña incorrectos.",
	"MFA_NO_CONFIGURADO":              "La verificación en dos pasos no está configurada.",
	"MFA_SECRETO_INVALIDO":            "No se pudo preparar la verificación en dos pasos. Vuelve a intentarlo.",
	"MFA_YA_ACTIVO":                   "La verificación en dos pasos ya está activa. Para cambiarla, pide a un administrador que la restablezca.",
	"MFA_CODIGO_REUTILIZADO":          "Ese código ya se usó. Espera el siguiente.",

	"APP_NO_ENCONTRADA":           "La aplicación no existe.",
	"APP_NOMBRE_INVALIDO":         "El nombre debe tener entre 2 y 80 caracteres.",
	"APP_NOMBRE_DUPLICADO":        "Ya existe una aplicación con ese nombre.",
	"APP_DESCRIPCION_INVALIDA":    "La descripción no puede superar los 300 caracteres.",
	"APP_TIPO_INVALIDO":           "El tipo de aplicación no es válido.",
	"APP_CLIENT_ID_INVALIDO":      "No se pudo generar el identificador de la aplicación. Vuelve a intentarlo.",
	"APP_SECRETO_INVALIDO":        "No se pudo generar el secreto. Vuelve a intentarlo.",
	"APP_URL_INICIO_INVALIDA":     "La URL de inicio debe ser una dirección https completa, de hasta 500 caracteres.",
	"APP_URL_LOGOUT_INVALIDA":     "La URL de logout debe ser una dirección https completa, de hasta 500 caracteres.",
	"APP_URL_ACCESO_INVALIDA":     "La URL de consulta de acceso debe ser una dirección https completa, de hasta 500 caracteres.",
	"APP_REDIRECT_URIS_INVALIDAS": "Escribe entre 1 y 10 direcciones de retorno, una por línea.",
	"APP_REDIRECT_URI_INVALIDA":   "Cada dirección de retorno debe ser una dirección https completa, sin #, de hasta 500 caracteres.",
	"APP_REDIRECT_URI_DUPLICADA":  "Hay una dirección de retorno repetida.",
	"APP_ESTADO_INVALIDO":         "El estado indicado no es válido.",
	"APP_SIN_PROBAR":              "Antes de activar la aplicación debes probar la conexión con éxito.",
	"APP_SIN_SECRETO":             "La aplicación no tiene un secreto vigente. Rota el secreto antes de activarla.",
	"APP_ES_PUBLICA":              "Las aplicaciones públicas no usan secreto.",
	"APP_GRACIA_INVALIDA":         "El periodo de gracia debe estar entre 0 y 168 horas.",
	"APP_SECRETO_NO_ENCONTRADO":   "El secreto no existe o ya estaba revocado.",
	"APP_NO_HABILITADA":           "La aplicación no está habilitada para este tenant.",
	"APP_ORDEN_INVALIDO":          "El orden debe estar entre 0 y 1000.",
	"APP_NOMBRE_VISIBLE_INVALIDO": "El nombre visible no puede superar los 80 caracteres.",
	"LLAVE_INVALIDA":              "No se pudo guardar la llave de firma.",
}

const mensajeNegocioGenerico = "No se pudo completar la operación. Revisa los datos."

// textoNegocio devuelve el mensaje para el usuario si el error es un rechazo de negocio.
func textoNegocio(err error) (string, bool) {
	codigo, ok := bd.CodigoNegocio(err)
	if !ok {
		return "", false
	}
	if texto, conocido := mensajesNegocio[codigo]; conocido {
		return texto, true
	}
	return mensajeNegocioGenerico, true
}

// errorInterno registra el detalle y muestra una página genérica.
func (s *Servidor) errorInterno(w http.ResponseWriter, r *http.Request, err error) {
	s.logger.ErrorContext(r.Context(), "error al atender la solicitud",
		slog.String("id", middleware.SolicitudDe(r.Context()).ID), slog.Any("error", err))
	s.vistas.Error(w, r, http.StatusInternalServerError)
}

// tenantID devuelve el tenant resuelto por el middleware: la única fuente válida.
func tenantID(r *http.Request) int64 {
	alcance, _ := middleware.AlcanceDe(r.Context())
	return alcance.Tenant.ID
}

// actor arma los datos de auditoría de quien hace la solicitud.
func actor(r *http.Request) auditoria.Actor {
	solicitud := middleware.SolicitudDe(r.Context())
	identidad, _ := middleware.IdentidadDe(r.Context())
	return auditoria.Actor{UsuarioID: identidad.UsuarioID, IP: solicitud.IP, Solicitud: solicitud.ID}
}

// aviso lee de la URL la clave del mensaje de éxito y devuelve su texto.
func aviso(r *http.Request) string {
	return avisos[r.URL.Query().Get("aviso")]
}

// redirigir envía al navegador a una ruta del mismo tenant tras un POST exitoso.
func (s *Servidor) redirigir(w http.ResponseWriter, r *http.Request, ruta, claveAviso string) {
	alcance, _ := middleware.AlcanceDe(r.Context())
	destino := alcance.Prefijo + ruta
	if claveAviso != "" {
		destino += "?aviso=" + url.QueryEscape(claveAviso)
	}
	// Destino local: prefijo ya validado por el middleware más una ruta fija del servidor.
	http.Redirect(w, r, destino, http.StatusSeeOther) // #nosec G710
}

// leerFormulario analiza el formulario y responde el error adecuado si no es válido.
func (s *Servidor) leerFormulario(w http.ResponseWriter, r *http.Request) bool {
	if err := r.ParseForm(); err != nil {
		s.vistas.Error(w, r, estadoDeLectura(err))
		return false
	}
	if !textoValido(r.PostForm) {
		s.vistas.Error(w, r, http.StatusBadRequest)
		return false
	}
	return true
}

func estadoDeLectura(err error) int {
	var demasiadoGrande *http.MaxBytesError
	if errors.As(err, &demasiadoGrande) {
		return http.StatusRequestEntityTooLarge
	}
	return http.StatusBadRequest
}

// idDeRuta lee el identificador numérico {id} de la ruta.
func idDeRuta(r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	return id, err == nil && id > 0
}

// numeroDePagina lee ?pagina= (desde 1).
func numeroDePagina(r *http.Request) int {
	pagina, err := strconv.Atoi(r.URL.Query().Get("pagina"))
	if err != nil || pagina < 1 || pagina > 100000 {
		return 1
	}
	return pagina
}

// entero convierte un campo de formulario; un valor inválido se vuelve 0 y lo rechaza el SP.
func entero(r *http.Request, campo string) int {
	valor, err := strconv.Atoi(r.PostFormValue(campo))
	if err != nil {
		return 0
	}
	return valor
}

func marcado(r *http.Request, campo string) bool {
	return r.PostFormValue(campo) != ""
}

// paginacion describe los enlaces Anterior / Siguiente de un listado.
type paginacion struct {
	Pagina    int
	Total     int
	Anterior  int // 0 = no hay
	Siguiente int // 0 = no hay
}

func nuevaPaginacion(pagina, total int) paginacion {
	p := paginacion{Pagina: pagina, Total: total}
	if pagina > 1 {
		p.Anterior = pagina - 1
	}
	if pagina*tamanoPagina < total {
		p.Siguiente = pagina + 1
	}
	return p
}

func formatoID(id int64) string { return strconv.FormatInt(id, 10) }

// textoValido rechaza formularios con bytes que no son UTF-8: MySQL no los acepta y
// ningún navegador los envía.
func textoValido(formulario url.Values) bool {
	for _, valores := range formulario {
		for _, valor := range valores {
			if !utf8.ValidString(valor) {
				return false
			}
		}
	}
	return true
}
