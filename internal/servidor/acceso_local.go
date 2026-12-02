package servidor

import (
	"net/http"

	"github.com/cabonifaz/baulapps/internal/middleware"
	"github.com/cabonifaz/baulapps/internal/tenants"
)

// accesoLocal simula una sesión de administrador para revisar las pantallas mientras no
// existe el inicio de sesión. PROVISIONAL: se elimina en la Fase 3, cuando el middleware
// de sesión real ocupe su lugar.
//
// Solo se activa con BAUL_ACCESO_LOCAL=1, que la configuración rechaza fuera de
// BAUL_ENTORNO=local, y en ese modo el servidor escucha únicamente en 127.0.0.1.
// En el tenant de plataforma actúa como super administrador; en los demás, como
// administrador del tenant.
func accesoLocal(siguiente http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		alcance, ok := middleware.AlcanceDe(r.Context())
		if !ok {
			siguiente.ServeHTTP(w, r)
			return
		}
		identidad := middleware.Identidad{
			TenantID: alcance.Tenant.ID,
			Nombre:   "Acceso local (sin login)",
			Rol:      middleware.RolAdminTenant,
		}
		if alcance.Tenant.ID == tenants.IDPlataforma {
			identidad.Rol = middleware.RolSuperAdmin
		}
		siguiente.ServeHTTP(w, r.WithContext(middleware.ConIdentidad(r.Context(), identidad)))
	})
}
