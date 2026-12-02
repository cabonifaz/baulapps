package middleware

import (
	"context"
	"log/slog"
	"net/http"
	"slices"

	"github.com/cabonifaz/baulapps/internal/tenants"
)

// Roles de la plataforma.
const (
	RolSuperAdmin  = "super_admin"
	RolAdminTenant = "admin_tenant"
	RolUsuario     = "usuario"
)

const claveIdentidad claveContexto = 100

// Identidad es el usuario autenticado de la solicitud.
type Identidad struct {
	UsuarioID int64
	TenantID  int64
	Nombre    string
	Correo    string
	Rol       string
}

// EsSuperAdmin indica si es un super administrador del tenant de plataforma.
func (i Identidad) EsSuperAdmin() bool {
	return i.Rol == RolSuperAdmin && i.TenantID == tenants.IDPlataforma
}

// AdministraTenant indica si puede configurar el tenant al que pertenece.
func (i Identidad) AdministraTenant() bool {
	return i.Rol == RolAdminTenant || i.EsSuperAdmin()
}

// ConIdentidad guarda en el contexto al usuario autenticado. Solo lo llama el
// middleware de sesión, después de validar la sesión contra la base de datos.
func ConIdentidad(ctx context.Context, identidad Identidad) context.Context {
	return context.WithValue(ctx, claveIdentidad, identidad)
}

// IdentidadDe devuelve al usuario autenticado, si lo hay.
func IdentidadDe(ctx context.Context) (Identidad, bool) {
	identidad, ok := ctx.Value(claveIdentidad).(Identidad)
	return identidad, ok
}

// ExigirRol deja pasar solo a usuarios autenticados del tenant de la solicitud que
// tengan alguno de los roles indicados. Sin sesión responde 401; con sesión de otro
// tenant o sin el rol responde 403 y registra el evento de seguridad.
func ExigirRol(paginas PaginasError, logger *slog.Logger, roles ...string) func(http.Handler) http.Handler {
	return func(siguiente http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			identidad, autenticado := IdentidadDe(r.Context())
			if !autenticado {
				paginas.Error(w, r, http.StatusUnauthorized)
				return
			}
			alcance, hayTenant := AlcanceDe(r.Context())
			if !hayTenant || !rolPermitido(identidad, alcance.Tenant.ID, roles) {
				logger.WarnContext(r.Context(), "acceso denegado",
					slog.String("evento", "acceso_denegado"),
					slog.String("id", SolicitudDe(r.Context()).ID),
					slog.Int64("usuario_id", identidad.UsuarioID),
					slog.Int64("tenant_id", identidad.TenantID),
					slog.String("rol", identidad.Rol),
					slog.String("ruta", r.URL.Path))
				paginas.Error(w, r, http.StatusForbidden)
				return
			}
			siguiente.ServeHTTP(w, r)
		})
	}
}

func rolPermitido(identidad Identidad, tenantID int64, roles []string) bool {
	if identidad.TenantID != tenantID || !slices.Contains(roles, identidad.Rol) {
		return false
	}
	// El rol de super administrador solo vale dentro del tenant de plataforma.
	return identidad.Rol != RolSuperAdmin || identidad.TenantID == tenants.IDPlataforma
}
