package middleware

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/cabonifaz/baulapps/internal/tenants"
)

type paginasFalsas struct{}

func (paginasFalsas) Error(w http.ResponseWriter, _ *http.Request, estado int) { w.WriteHeader(estado) }

func loggerSilencioso() *slog.Logger { return slog.New(slog.DiscardHandler) }

func TestIPCliente(t *testing.T) {
	casos := []struct {
		nombre, remota, xff string
		proxies             int
		esperada            string
	}{
		{"sin proxy ignora la cabecera", "10.0.0.1:5000", "1.1.1.1", 0, "10.0.0.1"},
		{"un proxy toma la última", "10.0.0.1:5000", "6.6.6.6, 2.2.2.2", 1, "2.2.2.2"},
		{"dos proxies toman la penúltima", "10.0.0.1:5000", "6.6.6.6, 2.2.2.2, 3.3.3.3", 2, "2.2.2.2"},
		{"cabecera corta usa la conexión", "10.0.0.1:5000", "2.2.2.2", 2, "10.0.0.1"},
		{"valor inválido usa la conexión", "10.0.0.1:5000", "no-es-ip", 1, "10.0.0.1"},
		{"sin cabecera usa la conexión", "10.0.0.1:5000", "", 1, "10.0.0.1"},
	}
	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			r := httptest.NewRequest(http.MethodGet, "/", nil)
			r.RemoteAddr = caso.remota
			if caso.xff != "" {
				r.Header.Set("X-Forwarded-For", caso.xff)
			}
			if got := IPCliente(r, caso.proxies); got != caso.esperada {
				t.Fatalf("IP = %q, se esperaba %q", got, caso.esperada)
			}
		})
	}
}

func TestLimitadorAgotaYRepone(t *testing.T) {
	reloj := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	l := NuevoLimitador(1, 2)
	l.ahora = func() time.Time { return reloj }

	for range 2 {
		if !l.Permitir("a") {
			t.Fatal("la ráfaga inicial debe permitirse")
		}
	}
	if l.Permitir("a") {
		t.Fatal("la tercera solicitud debe rechazarse")
	}
	if !l.Permitir("b") {
		t.Fatal("otra clave no debe verse afectada")
	}
	reloj = reloj.Add(time.Second)
	if !l.Permitir("a") {
		t.Fatal("tras un segundo debe reponerse una ficha")
	}
}

func TestLimitadorNoCreceSinLimite(t *testing.T) {
	reloj := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	l := NuevoLimitador(1, 1)
	l.ahora = func() time.Time { return reloj }
	for i := range maxClavesLimitador {
		l.cubos[string(rune(i))] = &cubo{visto: reloj}
	}
	if l.Permitir("nueva") {
		t.Fatal("con el mapa lleno y sin cubos liberables se debe rechazar")
	}
	reloj = reloj.Add(time.Minute)
	if !l.Permitir("nueva") {
		t.Fatal("al liberar cubos viejos se debe permitir")
	}
	if len(l.cubos) != 1 {
		t.Fatalf("cubos tras liberar = %d", len(l.cubos))
	}
}

func TestLimitarPorIPResponde429(t *testing.T) {
	limitador := NuevoLimitador(0.1, 1)
	h := Registrar(loggerSilencioso(), 0)(LimitarPorIP(limitador, paginasFalsas{})(
		http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) })))

	primera, segunda := httptest.NewRecorder(), httptest.NewRecorder()
	h.ServeHTTP(primera, httptest.NewRequest(http.MethodGet, "/", nil))
	h.ServeHTTP(segunda, httptest.NewRequest(http.MethodGet, "/", nil))
	if primera.Code != http.StatusOK || segunda.Code != http.StatusTooManyRequests {
		t.Fatalf("estados = %d, %d", primera.Code, segunda.Code)
	}
	if segunda.Header().Get("Retry-After") == "" {
		t.Fatal("falta Retry-After")
	}
}

func TestCabecerasSeguridad(t *testing.T) {
	h := CabecerasSeguridad(true)(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/", nil))

	esperadas := map[string]string{
		"X-Frame-Options":           "DENY",
		"X-Content-Type-Options":    "nosniff",
		"Referrer-Policy":           "same-origin",
		"Cache-Control":             "no-store",
		"Strict-Transport-Security": "max-age=63072000; includeSubDomains",
	}
	for cabecera, valor := range esperadas {
		if got := w.Header().Get(cabecera); got != valor {
			t.Errorf("%s = %q, se esperaba %q", cabecera, got, valor)
		}
	}
	csp := w.Header().Get("Content-Security-Policy")
	for _, prohibido := range []string{"unsafe-inline", "unsafe-eval", "*", "data:"} {
		if strings.Contains(csp, prohibido) {
			t.Errorf("la CSP no debe contener %q: %s", prohibido, csp)
		}
	}
	for _, requerido := range []string{"default-src 'none'", "script-src 'self'", "style-src 'self'", "frame-ancestors 'none'"} {
		if !strings.Contains(csp, requerido) {
			t.Errorf("la CSP debe contener %q: %s", requerido, csp)
		}
	}
}

func TestCabecerasSinHSTSFueraDeProduccion(t *testing.T) {
	h := CabecerasSeguridad(false)(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/", nil))
	if w.Header().Get("Strict-Transport-Security") != "" {
		t.Fatal("no debe enviarse HSTS en local")
	}
}

func TestLimitarCuerpo(t *testing.T) {
	var errLectura error
	h := LimitarCuerpo(4)(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		_, errLectura = new(bytes.Buffer).ReadFrom(r.Body)
	}))
	h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodPost, "/", strings.NewReader("demasiado largo")))
	if errLectura == nil {
		t.Fatal("se esperaba error al superar el tamaño máximo")
	}
}

func TestRegistrarNoEscribeLaQueryNiCabeceras(t *testing.T) {
	var salida bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&salida, nil))
	h := Registrar(logger, 0)(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))

	r := httptest.NewRequest(http.MethodGet, "/ruta?token=secreto-en-query", nil)
	r.Header.Set("Authorization", "Bearer secreto-en-cabecera")
	r.Header.Set("Cookie", "sesion=secreto-en-cookie")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)

	if strings.Contains(salida.String(), "secreto") {
		t.Fatalf("el log contiene datos sensibles: %s", salida.String())
	}
	if !strings.Contains(salida.String(), `"ruta":"/ruta"`) || w.Header().Get("X-Request-Id") == "" {
		t.Fatalf("log o identificador incompletos: %s", salida.String())
	}
}

func TestRecuperarDevuelve500Generico(t *testing.T) {
	var salida bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&salida, nil))
	h := Recuperar(logger, paginasFalsas{})(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		panic("detalle interno")
	}))
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/", nil))

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("estado = %d", w.Code)
	}
	if strings.Contains(w.Body.String(), "detalle interno") {
		t.Fatal("la respuesta expone el detalle del pánico")
	}
	if !strings.Contains(salida.String(), "detalle interno") {
		t.Fatal("el detalle debe quedar en el log")
	}
}

type buscadorFalso struct {
	tenants map[string]tenants.Tenant
	fallo   error
	pedidos []string
}

func (b *buscadorFalso) BuscarPorCodigo(_ context.Context, codigo string) (tenants.Tenant, error) {
	b.pedidos = append(b.pedidos, codigo)
	if b.fallo != nil {
		return tenants.Tenant{}, b.fallo
	}
	if t, ok := b.tenants[codigo]; ok {
		return t, nil
	}
	return tenants.Tenant{}, tenants.ErrNoEncontrado
}

func enrutadorDePrueba(b *buscadorFalso, dominio string) http.Handler {
	e := EnrutadorTenant{Buscador: b, DominioBase: dominio, Paginas: paginasFalsas{},
		Logger: loggerSilencioso(), RutasPlataforma: []string{"/estaticos/", "/salud"}}
	plataforma := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("plataforma"))
	})
	tenant := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		alcance, _ := AlcanceDe(r.Context())
		_, _ = w.Write([]byte("tenant=" + alcance.Tenant.Codigo + " prefijo=" + alcance.Prefijo + " ruta=" + r.URL.Path))
	})
	return Registrar(loggerSilencioso(), 0)(e.Enrutar(plataforma, tenant))
}

func nuevosTenantsDePrueba() *buscadorFalso {
	return &buscadorFalso{tenants: map[string]tenants.Tenant{
		"acme":    {ID: 2, Codigo: "acme", Estado: tenants.EstadoActivo},
		"globex":  {ID: 3, Codigo: "globex", Estado: tenants.EstadoActivo},
		"cerrado": {ID: 4, Codigo: "cerrado", Estado: tenants.EstadoSuspendido},
	}}
}

func TestEnrutadorTenant(t *testing.T) {
	casos := []struct {
		nombre, host, ruta string
		estado             int
		cuerpo             string
	}{
		{"ruta de tenant", "localhost", "/t/acme/panel", 200, "tenant=acme prefijo=/t/acme ruta=/panel"},
		{"raíz de tenant", "localhost", "/t/acme/", 200, "tenant=acme prefijo=/t/acme ruta=/"},
		{"sin barra final redirige", "localhost", "/t/acme", 308, ""},
		{"subdominio", "globex.baul.test", "/panel", 200, "tenant=globex prefijo= ruta=/panel"},
		{"subdominio con puerto y mayúsculas", "GLOBEX.baul.test:8080", "/", 200, "tenant=globex prefijo= ruta=/"},
		{"el subdominio manda sobre la ruta", "globex.baul.test", "/t/acme/", 200, "tenant=globex prefijo= ruta=/t/acme/"},
		{"subdominio anidado no es tenant", "a.b.baul.test", "/", 200, "plataforma"},
		{"dominio base es plataforma", "baul.test", "/", 200, "plataforma"},
		{"host ajeno es plataforma", "otro.com", "/", 200, "plataforma"},
		{"estáticos en subdominio son plataforma", "globex.baul.test", "/estaticos/css/baul.css", 200, "plataforma"},
		{"tenant inexistente", "localhost", "/t/nadie/", 404, ""},
		{"código con formato inválido", "localhost", "/t/Acme!/", 404, ""},
		{"tenant suspendido", "localhost", "/t/cerrado/", 403, ""},
	}
	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			r := httptest.NewRequest(http.MethodGet, caso.ruta, nil)
			r.Host = caso.host
			w := httptest.NewRecorder()
			enrutadorDePrueba(nuevosTenantsDePrueba(), "baul.test").ServeHTTP(w, r)
			if w.Code != caso.estado {
				t.Fatalf("estado = %d, se esperaba %d", w.Code, caso.estado)
			}
			if caso.cuerpo != "" && w.Body.String() != caso.cuerpo {
				t.Fatalf("cuerpo = %q, se esperaba %q", w.Body.String(), caso.cuerpo)
			}
		})
	}
}

func TestEnrutadorIgnoraElTenantEnviadoPorElUsuario(t *testing.T) {
	buscador := nuevosTenantsDePrueba()
	r := httptest.NewRequest(http.MethodPost, "/t/acme/panel?tenant_id=3&codigo=globex",
		strings.NewReader("tenant_id=3&codigo=globex"))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	r.Header.Set("X-Tenant-Id", "3")
	w := httptest.NewRecorder()
	enrutadorDePrueba(buscador, "").ServeHTTP(w, r)

	if !strings.HasPrefix(w.Body.String(), "tenant=acme ") {
		t.Fatalf("el tenant debe salir solo de la ruta: %q", w.Body.String())
	}
	if len(buscador.pedidos) != 1 || buscador.pedidos[0] != "acme" {
		t.Fatalf("códigos consultados = %v", buscador.pedidos)
	}
}

func TestEnrutadorSinDominioBaseNoUsaSubdominios(t *testing.T) {
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	r.Host = "acme.baul.test"
	w := httptest.NewRecorder()
	enrutadorDePrueba(nuevosTenantsDePrueba(), "").ServeHTTP(w, r)
	if w.Body.String() != "plataforma" {
		t.Fatalf("cuerpo = %q", w.Body.String())
	}
}

func TestEnrutadorRespondeNoDisponibleSiFallaLaBase(t *testing.T) {
	buscador := &buscadorFalso{fallo: errors.New("sin conexión")}
	w := httptest.NewRecorder()
	enrutadorDePrueba(buscador, "").ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/t/acme/", nil))
	if w.Code != http.StatusServiceUnavailable {
		t.Fatalf("estado = %d", w.Code)
	}
}
