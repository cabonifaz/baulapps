package integracion

import (
	"bytes"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-sql-driver/mysql"

	"github.com/cabonifaz/baulapps/internal/config"
	"github.com/cabonifaz/baulapps/internal/servidor"
	"github.com/cabonifaz/baulapps/internal/tenants"
)

func TestSPTenantResolver(t *testing.T) {
	repositorio := tenants.NuevoRepositorio(bdApp)
	ctx, cancelar := contexto()
	defer cancelar()

	plataforma, err := repositorio.BuscarPorCodigo(ctx, "plataforma")
	if err != nil {
		t.Fatalf("plataforma: %v", err)
	}
	if plataforma.ID != 1 || !plataforma.Activo() || plataforma.Nombre == "" {
		t.Fatalf("tenant de plataforma inesperado: %+v", plataforma)
	}
	if _, err := repositorio.BuscarPorCodigo(ctx, "no-existe"); !errors.Is(err, tenants.ErrNoEncontrado) {
		t.Fatalf("se esperaba ErrNoEncontrado, se obtuvo %v", err)
	}
}

func TestSPTenantResolverDistingueMayusculas(t *testing.T) {
	ctx, cancelar := contexto()
	defer cancelar()
	filas, err := bdApp.QueryContext(ctx, "CALL sp_tenant_resolver(?)", "PLATAFORMA")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = filas.Close() }()
	if filas.Next() {
		t.Fatal("el código debe compararse de forma exacta")
	}
	if err := filas.Err(); err != nil {
		t.Fatal(err)
	}
}

func TestSPTenantResolverAislaTenants(t *testing.T) {
	idAcme := crearTenant(t, "it-acme", "Acme", tenants.EstadoActivo)
	idGlobex := crearTenant(t, "it-globex", "Globex", tenants.EstadoSuspendido)
	repositorio := tenants.NuevoRepositorio(bdApp)
	ctx, cancelar := contexto()
	defer cancelar()

	acme, err := repositorio.BuscarPorCodigo(ctx, "it-acme")
	if err != nil || acme.ID != idAcme || acme.Nombre != "Acme" || !acme.Activo() {
		t.Fatalf("acme: %+v, %v", acme, err)
	}
	globex, err := repositorio.BuscarPorCodigo(ctx, "it-globex")
	if err != nil || globex.ID != idGlobex || globex.Nombre != "Globex" || globex.Activo() {
		t.Fatalf("globex: %+v, %v", globex, err)
	}
}

// El usuario de la aplicación solo puede ejecutar SP: nunca leer ni escribir tablas.
func TestUsuarioDeAplicacionSoloTieneExecute(t *testing.T) {
	sentencias := []string{
		"SELECT id FROM tenants LIMIT 1",
		"INSERT INTO tenants (codigo, nombre) VALUES ('intruso', 'Intruso')",
		"UPDATE tenants SET nombre = 'x' WHERE id = 1",
		"DELETE FROM tenants WHERE id = 1",
		"DROP PROCEDURE sp_tenant_resolver",
		"CREATE TABLE intrusa (id INT)",
	}
	for _, sentencia := range sentencias {
		t.Run(sentencia, func(t *testing.T) {
			ctx, cancelar := contexto()
			defer cancelar()
			_, err := bdApp.ExecContext(ctx, sentencia)
			var errMySQL *mysql.MySQLError
			if !errors.As(err, &errMySQL) {
				t.Fatalf("se esperaba un rechazo de MySQL, se obtuvo %v", err)
			}
			const tablaDenegada, rutinaDenegada, baseDenegada = 1142, 1370, 1044
			if errMySQL.Number != tablaDenegada && errMySQL.Number != rutinaDenegada && errMySQL.Number != baseDenegada {
				t.Fatalf("error inesperado %d: %s", errMySQL.Number, errMySQL.Message)
			}
		})
	}
}

func handlerDePrueba(t *testing.T, dominioBase string, registro *bytes.Buffer) http.Handler {
	t.Helper()
	logger := slog.New(slog.NewJSONHandler(registro, nil))
	cfg := config.Config{Entorno: "test", DominioBase: dominioBase, LimitePorSegundo: 1000, LimiteRafaga: 1000}
	srv, err := servidor.Nuevo(cfg, bdApp, logger)
	if err != nil {
		t.Fatal(err)
	}
	handler, err := srv.Handler()
	if err != nil {
		t.Fatal(err)
	}
	return handler
}

func pedir(handler http.Handler, host, ruta string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(http.MethodGet, ruta, nil)
	r.Host = host
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, r)
	return w
}

func TestServidorResuelveTenantsContraLaBase(t *testing.T) {
	crearTenant(t, "it-acme", "Acme Industrias", tenants.EstadoActivo)
	crearTenant(t, "it-globex", "Globex Corp", tenants.EstadoActivo)
	crearTenant(t, "it-cerrado", "Cerrado SA", tenants.EstadoSuspendido)
	var registro bytes.Buffer
	handler := handlerDePrueba(t, "baul.test", &registro)

	casos := []struct {
		nombre, host, ruta string
		estado             int
		contiene, excluye  string
	}{
		{"salud", "baul.test", "/salud", 200, "ok", ""},
		{"portada", "baul.test", "/", 200, "Baúl", "Acme"},
		{"tenant por ruta", "baul.test", "/t/it-acme/", 200, "Acme Industrias", "Globex"},
		{"tenant por subdominio", "it-globex.baul.test", "/", 200, "Globex Corp", "Acme"},
		{"tenant inexistente", "baul.test", "/t/it-nadie/", 404, "no existe", ""},
		{"tenant suspendido", "baul.test", "/t/it-cerrado/", 403, "No tienes permiso", "Cerrado SA"},
		{"ruta desconocida de tenant", "baul.test", "/t/it-acme/nada", 404, "no existe", ""},
		{"listado de estáticos", "baul.test", "/estaticos/", 404, "", ""},
		{"archivo estático", "baul.test", "/estaticos/css/baul.css", 200, "--color-primario", ""},
	}
	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			w := pedir(handler, caso.host, caso.ruta)
			if w.Code != caso.estado {
				t.Fatalf("estado = %d, se esperaba %d", w.Code, caso.estado)
			}
			cuerpo := w.Body.String()
			if caso.contiene != "" && !strings.Contains(cuerpo, caso.contiene) {
				t.Errorf("la respuesta no contiene %q", caso.contiene)
			}
			if caso.excluye != "" && strings.Contains(cuerpo, caso.excluye) {
				t.Errorf("la respuesta no debe contener %q", caso.excluye)
			}
			if w.Header().Get("Content-Security-Policy") == "" || w.Header().Get("X-Request-Id") == "" {
				t.Error("faltan cabeceras de seguridad o identificador")
			}
		})
	}
	if !strings.Contains(registro.String(), `"evento":"tenant_suspendido"`) {
		t.Error("el acceso a un tenant suspendido debe quedar registrado")
	}
}

func TestServidorNoEnviaHSTSEnPruebasYSiEnProduccion(t *testing.T) {
	var registro bytes.Buffer
	if hsts := pedir(handlerDePrueba(t, "", &registro), "localhost", "/").Header().Get("Strict-Transport-Security"); hsts != "" {
		t.Fatalf("HSTS inesperado en test: %q", hsts)
	}
	cfg := config.Config{Entorno: "prod", LimitePorSegundo: 1000, LimiteRafaga: 1000}
	srv, err := servidor.Nuevo(cfg, bdApp, slog.New(slog.DiscardHandler))
	if err != nil {
		t.Fatal(err)
	}
	handler, err := srv.Handler()
	if err != nil {
		t.Fatal(err)
	}
	if pedir(handler, "localhost", "/").Header().Get("Strict-Transport-Security") == "" {
		t.Fatal("falta HSTS en producción")
	}
}
