package middleware

import (
	"bytes"
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/cabonifaz/baulapps/internal/tenants"
)

func TestExigirRol(t *testing.T) {
	const tenantAcme, tenantGlobex = 2, 3
	casos := []struct {
		nombre    string
		identidad *Identidad
		tenantID  int64
		roles     []string
		estado    int
	}{
		{"sin sesión", nil, tenantAcme, []string{RolAdminTenant}, http.StatusUnauthorized},
		{"administrador en su tenant", &Identidad{UsuarioID: 1, TenantID: tenantAcme, Nombre: "Ana", Rol: RolAdminTenant}, tenantAcme, []string{RolAdminTenant}, http.StatusOK},
		{"administrador en otro tenant", &Identidad{UsuarioID: 1, TenantID: tenantGlobex, Nombre: "Ana", Rol: RolAdminTenant}, tenantAcme, []string{RolAdminTenant}, http.StatusForbidden},
		{"usuario sin el rol", &Identidad{UsuarioID: 1, TenantID: tenantAcme, Nombre: "Ana", Rol: RolUsuario}, tenantAcme, []string{RolAdminTenant}, http.StatusForbidden},
		{"super administrador en plataforma", &Identidad{UsuarioID: 1, TenantID: tenants.IDPlataforma, Nombre: "Root", Rol: RolSuperAdmin}, tenants.IDPlataforma, []string{RolSuperAdmin}, http.StatusOK},
		{"rol de super administrador fuera de plataforma", &Identidad{UsuarioID: 1, TenantID: tenantAcme, Nombre: "Falso", Rol: RolSuperAdmin}, tenantAcme, []string{RolSuperAdmin, RolAdminTenant}, http.StatusForbidden},
		{"super administrador en tenant ajeno", &Identidad{UsuarioID: 1, TenantID: tenants.IDPlataforma, Nombre: "Root", Rol: RolSuperAdmin}, tenantAcme, []string{RolSuperAdmin}, http.StatusForbidden},
	}
	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			var registro bytes.Buffer
			guardia := ExigirRol(paginasFalsas{}, slog.New(slog.NewJSONHandler(&registro, nil)), caso.roles...)
			llamado := false
			h := guardia(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { llamado = true }))

			ctx := context.WithValue(context.Background(), claveAlcance, AlcanceTenant{Tenant: tenants.Tenant{ID: caso.tenantID}})
			if caso.identidad != nil {
				ctx = ConIdentidad(ctx, *caso.identidad)
			}
			w := httptest.NewRecorder()
			h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/x", nil).WithContext(ctx))

			if w.Code != caso.estado {
				t.Fatalf("estado = %d, se esperaba %d", w.Code, caso.estado)
			}
			if llamado != (caso.estado == http.StatusOK) {
				t.Fatalf("el handler protegido se ejecutó = %v", llamado)
			}
			if registrado := strings.Contains(registro.String(), "acceso_denegado"); registrado != (caso.estado == http.StatusForbidden) {
				t.Fatalf("evento de seguridad registrado = %v", registrado)
			}
		})
	}
}

func TestExigirRolSinTenantResueltoDeniega(t *testing.T) {
	guardia := ExigirRol(paginasFalsas{}, loggerSilencioso(), RolAdminTenant)
	h := guardia(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { t.Fatal("no debe ejecutarse") }))
	ctx := ConIdentidad(context.Background(), Identidad{UsuarioID: 1, TenantID: 2, Nombre: "Ana", Rol: RolAdminTenant})
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/x", nil).WithContext(ctx))
	if w.Code != http.StatusForbidden {
		t.Fatalf("estado = %d", w.Code)
	}
}

func TestCapacidadesDeLaIdentidad(t *testing.T) {
	super := Identidad{TenantID: tenants.IDPlataforma, Rol: RolSuperAdmin}
	falsoSuper := Identidad{TenantID: 5, Rol: RolSuperAdmin}
	admin := Identidad{TenantID: 5, Rol: RolAdminTenant}
	usuario := Identidad{TenantID: 5, Rol: RolUsuario}

	if !super.EsSuperAdmin() || falsoSuper.EsSuperAdmin() || admin.EsSuperAdmin() {
		t.Error("EsSuperAdmin exige el rol y el tenant de plataforma")
	}
	if !super.AdministraTenant() || !admin.AdministraTenant() || usuario.AdministraTenant() || falsoSuper.AdministraTenant() {
		t.Error("AdministraTenant devuelve valores inesperados")
	}
}
