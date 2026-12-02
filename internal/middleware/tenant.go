package middleware

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"strings"

	"github.com/cabonifaz/baulapps/internal/tenants"
)

const prefijoRutaTenant = "/t/"

// EnrutadorTenant decide si una solicitud pertenece a un tenant (por subdominio o
// por /t/{codigo}) y la entrega al handler de tenant con el alcance en el contexto.
// El tenant jamás se toma de formularios, query ni cuerpo.
type EnrutadorTenant struct {
	Buscador    tenants.Buscador
	DominioBase string
	Paginas     PaginasError
	Logger      *slog.Logger
	// RutasPlataforma son prefijos que siempre atiende la plataforma (p. ej. /estaticos/).
	RutasPlataforma []string
}

// Enrutar devuelve el handler que reparte entre la plataforma y el tenant.
func (e EnrutadorTenant) Enrutar(plataforma, tenant http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		codigo, prefijo, esTenant := e.identificar(r)
		if !esTenant {
			plataforma.ServeHTTP(w, r)
			return
		}
		if !tenants.CodigoValido(codigo) {
			e.Paginas.Error(w, r, http.StatusNotFound)
			return
		}
		if prefijo != "" && r.URL.Path == prefijo {
			// Destino local y con código ya validado: no hay redirección abierta.
			http.Redirect(w, r, prefijo+"/", http.StatusPermanentRedirect) // #nosec G710
			return
		}

		encontrado, err := e.Buscador.BuscarPorCodigo(r.Context(), codigo)
		switch {
		case errors.Is(err, tenants.ErrNoEncontrado):
			e.Paginas.Error(w, r, http.StatusNotFound)
			return
		case err != nil:
			e.Logger.ErrorContext(r.Context(), "no se pudo resolver el tenant",
				slog.String("id", SolicitudDe(r.Context()).ID), slog.Any("error", err))
			e.Paginas.Error(w, r, http.StatusServiceUnavailable)
			return
		}

		SolicitudDe(r.Context()).TenantID = encontrado.ID
		if !encontrado.Activo() {
			e.Logger.WarnContext(r.Context(), "acceso a tenant suspendido",
				slog.String("evento", "tenant_suspendido"),
				slog.String("id", SolicitudDe(r.Context()).ID),
				slog.Int64("tenant_id", encontrado.ID))
			e.Paginas.Error(w, r, http.StatusForbidden)
			return
		}
		tenant.ServeHTTP(w, conAlcance(r, AlcanceTenant{Tenant: encontrado, Prefijo: prefijo}))
	})
}

// identificar extrae el código del tenant del subdominio o de la ruta.
func (e EnrutadorTenant) identificar(r *http.Request) (codigo, prefijo string, esTenant bool) {
	for _, reservada := range e.RutasPlataforma {
		if strings.HasPrefix(r.URL.Path, reservada) {
			return "", "", false
		}
	}
	if codigo, ok := e.codigoDeSubdominio(r.Host); ok {
		return codigo, "", true
	}
	resto, ok := strings.CutPrefix(r.URL.Path, prefijoRutaTenant)
	if !ok {
		return "", "", false
	}
	codigo, _, _ = strings.Cut(resto, "/")
	return codigo, prefijoRutaTenant + codigo, true
}

func (e EnrutadorTenant) codigoDeSubdominio(host string) (string, bool) {
	if e.DominioBase == "" {
		return "", false
	}
	if sinPuerto, _, err := net.SplitHostPort(host); err == nil {
		host = sinPuerto
	}
	codigo, ok := strings.CutSuffix(strings.ToLower(host), "."+e.DominioBase)
	if !ok || codigo == "" || strings.Contains(codigo, ".") {
		return "", false
	}
	return codigo, true
}

// conAlcance guarda el tenant en el contexto y quita el prefijo /t/{codigo} de la ruta.
func conAlcance(r *http.Request, alcance AlcanceTenant) *http.Request {
	ctx := context.WithValue(r.Context(), claveAlcance, alcance)
	if alcance.Prefijo == "" {
		return r.WithContext(ctx)
	}
	copia := r.Clone(ctx)
	copia.URL.Path = strings.TrimPrefix(r.URL.Path, alcance.Prefijo)
	copia.URL.RawPath = ""
	return copia
}
