package servidor

import (
	"net/http"

	"github.com/cabonifaz/baulapps/internal/middleware"
)

// ruta une un patrón de http.ServeMux con su handler.
type ruta struct {
	patron  string
	handler http.HandlerFunc
}

// rutasTenant registra las rutas que viven dentro de un tenant. Cada grupo declara aquí
// mismo quién puede usarlo; toda ruta nueva debe sumarse también a las listas de
// pruebas/integracion/acceso_test.go.
func (s *Servidor) rutasTenant() http.Handler {
	mux := http.NewServeMux()
	persona := s.exigir(middleware.RolUsuario, middleware.RolAdminTenant, middleware.RolSuperAdmin)
	admin := s.exigir(middleware.RolAdminTenant, middleware.RolSuperAdmin)
	super := s.exigir(middleware.RolSuperAdmin)
	sinGuardia := func(h http.Handler) http.Handler { return h }
	conSesion := func(h http.Handler) http.Handler { return s.conSesion(h.ServeHTTP) }

	registrar(mux, sinGuardia, s.rutasPublicas())
	registrar(mux, conSesion, s.rutasDeMFA())
	registrar(mux, persona, s.rutasDePersona())
	registrar(mux, admin, s.rutasDeAdministrador())
	registrar(mux, admin, s.rutasDeMarca())
	registrar(mux, super, s.rutasDeSuperAdministrador())
	mux.HandleFunc("/", s.noEncontrado)
	return mux
}

func registrar(mux *http.ServeMux, guardia func(http.Handler) http.Handler, rutas []ruta) {
	for _, r := range rutas {
		mux.Handle(r.patron, guardia(r.handler))
	}
}

// frenar aplica a un handler el límite estricto de intentos por IP (login, MFA, recuperación).
func (s *Servidor) frenar(handler http.HandlerFunc) http.HandlerFunc {
	return middleware.LimitarPorIP(s.limiteAcceso, s.vistas)(handler).ServeHTTP
}

// rutasPublicas no exigen sesión: la marca del tenant y las pantallas de acceso.
func (s *Servidor) rutasPublicas() []ruta {
	return []ruta{
		{"GET /tema.css", s.temaPublicado},
		{"GET /marca/{tipo}", s.imagenPublicada},
		{"GET /ingresar", s.verIngreso},
		{"POST /ingresar", s.frenar(s.ingresar)},
		{"GET /ingresar/mfa", s.verCodigoMFA},
		{"POST /ingresar/mfa", s.frenar(s.verificarCodigoMFA)},
		{"GET /recuperar", s.verRecuperar},
		{"POST /recuperar", s.frenar(s.recuperar)},
		{"POST /salir", s.salir},
	}
}

// rutasDeMFA exigen sesión, aunque todavía le falte configurar el MFA obligatorio.
func (s *Servidor) rutasDeMFA() []ruta {
	return []ruta{
		{"GET /cuenta/mfa", s.verMFA},
		{"POST /cuenta/mfa/iniciar", s.iniciarMFA},
		{"GET /cuenta/mfa/qr", s.qrMFA},
		{"POST /cuenta/mfa/confirmar", s.frenar(s.confirmarMFA)},
	}
}

// rutasDePersona: cualquier usuario con sesión completa.
func (s *Servidor) rutasDePersona() []ruta {
	return []ruta{
		{"GET /{$}", s.inicioTenant},
		{"GET /cuenta", s.verCuenta},
		{"POST /cuenta/clave", s.cambiarClave},
		{"GET /apps/{id}/icono", s.iconoDeApp},
	}
}

// rutasDeAdministrador: administrador del tenant (y super administrador en la plataforma).
func (s *Servidor) rutasDeAdministrador() []ruta {
	return []ruta{
		{"GET /usuarios", s.verUsuarios},
		{"POST /usuarios", s.crearUsuario},
		{"GET /usuarios/{id}", s.verUsuario},
		{"POST /usuarios/{id}", s.guardarUsuario},
		{"POST /usuarios/{id}/codigo", s.generarCodigoAcceso},
		{"POST /usuarios/{id}/mfa/restablecer", s.restablecerMFA},

		{"GET /configuracion/identidad", s.verIdentidad},
		{"POST /configuracion/identidad", s.guardarIdentidad},
		{"GET /configuracion/preferencias", s.verPreferencias},
		{"POST /configuracion/preferencias", s.guardarPreferencias},
		{"GET /configuracion/seguridad", s.verSeguridad},
		{"POST /configuracion/seguridad", s.guardarSeguridad},
		{"GET /configuracion/campos", s.verCampos},
		{"POST /configuracion/campos", s.crearCampo},
		{"POST /configuracion/campos/{id}", s.guardarCampo},
		{"POST /configuracion/campos/{id}/eliminar", s.eliminarCampo},
		{"GET /configuracion/auditoria", s.verAuditoria},
		{"GET /configuracion/eventos", s.verEventos},
		{"GET /configuracion/baul", s.verConfigBaul},
		{"POST /configuracion/baul/preferencias", s.guardarPreferenciaBaul},
		{"POST /configuracion/baul/apps/{id}", s.guardarAppDeBaul},
	}
}

func (s *Servidor) rutasDeMarca() []ruta {
	return []ruta{
		{"GET /configuracion/marca", s.verMarca},
		{"POST /configuracion/marca", s.guardarBorradorMarca},
		{"POST /configuracion/marca/publicar", s.publicarMarca},
		{"POST /configuracion/marca/descartar", s.descartarBorradorMarca},
		{"POST /configuracion/marca/imagenes/{tipo}", s.subirImagenMarca},
		{"POST /configuracion/marca/imagenes/{tipo}/quitar", s.quitarImagenMarca},
		{"GET /configuracion/marca/vista-previa", s.vistaPreviaMarca},
		{"GET /configuracion/marca/borrador/tema.css", s.temaBorrador},
		{"GET /configuracion/marca/borrador/{tipo}", s.imagenBorrador},
	}
}

// rutasDeSuperAdministrador: solo el super administrador, dentro del tenant plataforma.
func (s *Servidor) rutasDeSuperAdministrador() []ruta {
	return []ruta{
		{"GET /plataforma/tenants", s.verTenants},
		{"POST /plataforma/tenants", s.crearTenant},
		{"POST /plataforma/tenants/{id}/estado", s.cambiarEstadoTenant},
		{"GET /plataforma/tenants/{id}/administrador", s.verAdministradorDeTenant},
		{"POST /plataforma/tenants/{id}/administrador", s.crearAdministradorDeTenant},

		{"GET /plataforma/apps", s.verApps},
		{"POST /plataforma/apps", s.crearApp},
		{"GET /plataforma/apps/{id}", s.verApp},
		{"POST /plataforma/apps/{id}", s.guardarApp},
		{"POST /plataforma/apps/{id}/icono", s.subirIconoApp},
		{"POST /plataforma/apps/{id}/probar", s.probarApp},
		{"POST /plataforma/apps/{id}/estado", s.cambiarEstadoApp},
		{"POST /plataforma/apps/{id}/secreto", s.rotarSecretoApp},
		{"POST /plataforma/apps/{id}/secretos/{secreto}/revocar", s.revocarSecretoApp},
		{"POST /plataforma/apps/{id}/tenants", s.habilitarTenantApp},
	}
}
