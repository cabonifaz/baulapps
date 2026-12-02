package servidor

import (
	"context"
	"net/http"
	"strings"

	"github.com/cabonifaz/baulapps/internal/acceso"
	"github.com/cabonifaz/baulapps/internal/middleware"
)

const (
	cookieSesion = "baul_sesion"
	// largoIDSesion es el largo en base64url de los 32 bytes del identificador.
	largoIDSesion = 43

	rutaIngresar      = "/ingresar"
	rutaCodigoMFA     = "/ingresar/mfa"
	rutaConfigurarMFA = "/cuenta/mfa"
)

type claveContexto int

const claveSesion claveContexto = 1

// sesionActual es la sesión de la solicitud. Puede estar incompleta (falta el código
// MFA o falta configurarlo); solo una sesión completa se convierte en identidad.
type sesionActual struct {
	acceso.Sesion
	IDHash string
}

func sesionDe(ctx context.Context) (sesionActual, bool) {
	sesion, ok := ctx.Value(claveSesion).(sesionActual)
	return sesion, ok
}

// pasoPendiente devuelve la pantalla que debe completar una sesión incompleta.
func (s sesionActual) pasoPendiente() string {
	if s.FaltaCodigoMFA() {
		return rutaCodigoMFA
	}
	return rutaConfigurarMFA
}

// autenticarSesion lee la cookie, busca la sesión en MySQL (siempre dentro del tenant de
// la solicitud) y, si está completa, deja la identidad en el contexto.
func (s *Servidor) autenticarSesion(siguiente http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		alcance, hayTenant := middleware.AlcanceDe(r.Context())
		cookie, err := r.Cookie(cookieSesion)
		if !hayTenant || err != nil || esRecursoDeMarca(r.URL.Path) {
			siguiente.ServeHTTP(w, r)
			return
		}
		if len(cookie.Value) != largoIDSesion {
			s.quitarCookie(w, r)
			siguiente.ServeHTTP(w, r)
			return
		}
		idHash := acceso.HashSesion(cookie.Value)
		sesion, vigente, err := s.acceso.Sesion(r.Context(), alcance.Tenant.ID, idHash)
		if err != nil {
			s.errorInterno(w, r, err)
			return
		}
		if !vigente {
			s.quitarCookie(w, r)
			siguiente.ServeHTTP(w, r)
			return
		}
		ctx := context.WithValue(r.Context(), claveSesion, sesionActual{Sesion: sesion, IDHash: idHash})
		if sesion.Completa() {
			ctx = middleware.ConIdentidad(ctx, middleware.Identidad{
				UsuarioID: sesion.UsuarioID, TenantID: alcance.Tenant.ID,
				Nombre: sesion.Nombre, Correo: sesion.Correo, Rol: sesion.Rol,
			})
		}
		siguiente.ServeHTTP(w, r.WithContext(ctx))
	})
}

// esRecursoDeMarca evita consultar la sesión para el tema y las imágenes públicas.
func esRecursoDeMarca(ruta string) bool {
	return ruta == "/tema.css" || strings.HasPrefix(ruta, "/marca/")
}

// exigir protege una ruta por rol. Sin identidad, un GET lleva a la pantalla que
// corresponde (ingresar o completar el MFA); lo demás lo decide middleware.ExigirRol.
func (s *Servidor) exigir(roles ...string) func(http.Handler) http.Handler {
	porRol := middleware.ExigirRol(s.vistas, s.logger, roles...)
	return func(siguiente http.Handler) http.Handler {
		protegido := porRol(siguiente)
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if _, autenticado := middleware.IdentidadDe(r.Context()); !autenticado && r.Method == http.MethodGet {
				s.redirigir(w, r, s.dondeIngresar(r), "")
				return
			}
			protegido.ServeHTTP(w, r)
		})
	}
}

func (s *Servidor) dondeIngresar(r *http.Request) string {
	if sesion, hay := sesionDe(r.Context()); hay && !sesion.Completa() {
		return sesion.pasoPendiente()
	}
	return rutaIngresar
}

// conSesion exige una sesión cuya contraseña ya fue verificada y a la que no le falta
// el código MFA. Admite la sesión que aún debe configurar su MFA obligatorio.
func (s *Servidor) conSesion(handler http.HandlerFunc) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		sesion, hay := sesionDe(r.Context())
		if hay && !sesion.FaltaCodigoMFA() {
			handler(w, r)
			return
		}
		if r.Method == http.MethodGet {
			s.redirigir(w, r, s.dondeIngresar(r), "")
			return
		}
		s.vistas.Error(w, r, http.StatusUnauthorized)
	})
}

// ponerCookie entrega el identificador de sesión al navegador. La cookie vive solo
// bajo la dirección del tenant, no es legible desde JavaScript y no viaja en
// solicitudes de otros sitios.
func (s *Servidor) ponerCookie(w http.ResponseWriter, r *http.Request, id string) {
	http.SetCookie(w, s.cookie(r, id, 0))
}

func (s *Servidor) quitarCookie(w http.ResponseWriter, r *http.Request) {
	http.SetCookie(w, s.cookie(r, "", -1))
}

func (s *Servidor) cookie(r *http.Request, valor string, vida int) *http.Cookie {
	alcance, _ := middleware.AlcanceDe(r.Context())
	// Secure se activa en todo ambiente con HTTPS; en local y en pruebas no lo hay.
	return &http.Cookie{ // #nosec G124
		Name:     cookieSesion,
		Value:    valor,
		Path:     alcance.Prefijo + "/",
		MaxAge:   vida,
		HttpOnly: true,
		Secure:   s.cfg.EsProduccion(),
		SameSite: http.SameSiteLaxMode,
	}
}
