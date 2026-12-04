package apps

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strings"
	"testing"
	"time"

	"github.com/cabonifaz/baulapps/internal/bd"
)

func TestURLValida(t *testing.T) {
	casos := []struct {
		url       string
		httpLocal bool
		valida    bool
	}{
		{"https://app.example/", false, true},
		{"https://app.example:8443/auth/callback?x=1", false, true},
		{"http://app.example/", false, false},
		{"http://app.example/", true, false},
		{"http://127.0.0.1:3000/cb", true, true},
		{"http://localhost:3000/cb", true, true},
		{"http://127.0.0.1:3000/cb", false, false},
		{"https://usuario:clave@app.example/", false, false},
		{"https://app.example/cb#fragmento", false, false},
		{"https://app.example/cb#", false, false},
		{"javascript:alert(1)", false, false},
		{"//app.example/", false, false},
		{"https:///sin-host", false, false},
		{"https://app.example/con espacio", false, false},
		{"https://aplicación.example/", false, false},
		{"https://app.example/" + strings.Repeat("a", 500), false, false},
		{"", false, false},
	}
	for _, caso := range casos {
		if obtenido := URLValida(caso.url, caso.httpLocal); obtenido != caso.valida {
			t.Errorf("URLValida(%q, %v) = %v, se esperaba %v", caso.url, caso.httpLocal, obtenido, caso.valida)
		}
	}
}

func TestValidarSenalaElCampo(t *testing.T) {
	valida := App{URLInicio: "https://a.example/", URLAcceso: "https://a.example/api/sso/access",
		RedirectURIs: []string{"https://a.example/cb"}}
	if err := Validar(valida, false); err != nil {
		t.Fatalf("app válida rechazada: %v", err)
	}
	casos := map[string]func(a *App){
		"APP_URL_INICIO_INVALIDA":   func(a *App) { a.URLInicio = "http://a.example/" },
		"APP_URL_LOGOUT_INVALIDA":   func(a *App) { a.URLLogout = "nada" },
		"APP_URL_ACCESO_INVALIDA":   func(a *App) { a.URLAcceso = "" },
		"APP_REDIRECT_URI_INVALIDA": func(a *App) { a.RedirectURIs = []string{"https://a.example/cb", "app://cb"} },
	}
	for codigo, alterar := range casos {
		app := valida
		alterar(&app)
		if obtenido, _ := bd.CodigoNegocio(Validar(app, false)); obtenido != codigo {
			t.Errorf("se esperaba %s, se obtuvo %q", codigo, obtenido)
		}
	}
}

func TestSecretosYClientID(t *testing.T) {
	secreto, hash := NuevoSecreto()
	otro, _ := NuevoSecreto()
	if secreto == otro || !strings.HasPrefix(secreto, PrefijoSecreto) || len(secreto) != len(PrefijoSecreto)+43 {
		t.Fatalf("secreto inesperado: %q", secreto)
	}
	if hash != HashSecreto(secreto) || len(hash) != 64 || strings.Contains(hash, secreto) {
		t.Fatalf("hash inesperado: %q", hash)
	}
	if id := NuevoClientID(); len(id) != 32 || id == NuevoClientID() {
		t.Fatalf("client_id inesperado: %q", id)
	}
}

func TestLineasDeURIs(t *testing.T) {
	lista := LineasDeURIs(" https://a.example/cb \r\n\r\nhttps://b.example/cb\n")
	if len(lista) != 2 || lista[0] != "https://a.example/cb" || lista[1] != "https://b.example/cb" {
		t.Fatalf("lista: %q", lista)
	}
	if vacia := LineasDeURIs("  \n"); vacia == nil || len(vacia) != 0 {
		t.Fatalf("un texto vacío debe dar una lista vacía, no nil: %#v", vacia)
	}
}

func TestIPPublica(t *testing.T) {
	prohibidas := []string{"127.0.0.1", "10.1.2.3", "172.16.0.9", "192.168.1.1", "169.254.169.254", "0.0.0.0",
		"100.64.0.1", "::1", "fe80::1", "fc00::1", "::ffff:127.0.0.1", "::ffff:10.0.0.1", "224.0.0.1", "64:ff9b::a00:1"}
	for _, ip := range prohibidas {
		if IPPublica(netip.MustParseAddr(ip)) {
			t.Errorf("%s debería estar prohibida", ip)
		}
	}
	for _, ip := range []string{"8.8.8.8", "190.12.34.56", "2606:4700:4700::1111"} {
		if !IPPublica(netip.MustParseAddr(ip)) {
			t.Errorf("%s debería estar permitida", ip)
		}
	}
}

func TestConsultorNoConectaConRedInterna(t *testing.T) {
	interna := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		t.Error("el consultor llegó a un servidor de la red interna")
	}))
	defer interna.Close()

	_, err := NuevoConsultor(false).Preguntar(context.Background(), interna.URL, "token")
	if !errors.Is(err, errDestinoProhibido) {
		t.Fatalf("se esperaba el rechazo por red interna, se obtuvo: %v", err)
	}
}

func TestPreguntarLeeLaRespuestaDeLaApp(t *testing.T) {
	respuestas := map[string]func(w http.ResponseWriter){
		"/con": func(w http.ResponseWriter) {
			w.Header().Set("Content-Type", "application/json; charset=utf-8")
			_, _ = io.WriteString(w, `{"acceso":true,"rol":"  Jefa de\nárea  "}`)
		},
		"/sin": func(w http.ResponseWriter) {
			w.Header().Set("Content-Type", "application/json")
			_, _ = io.WriteString(w, `{"acceso":false,"rol":"ignorado"}`)
		},
		"/sin-campo": func(w http.ResponseWriter) {
			w.Header().Set("Content-Type", "application/json")
			_, _ = io.WriteString(w, `{"rol":"Jefa"}`)
		},
		"/html": func(w http.ResponseWriter) {
			w.Header().Set("Content-Type", "text/html")
			_, _ = io.WriteString(w, `{"acceso":true}`)
		},
		"/error": func(w http.ResponseWriter) { w.WriteHeader(http.StatusInternalServerError) },
		"/redirige": func(w http.ResponseWriter) {
			w.Header().Set("Location", "/con")
			w.WriteHeader(http.StatusFound)
		},
		"/enorme": func(w http.ResponseWriter) {
			w.Header().Set("Content-Type", "application/json")
			_, _ = io.WriteString(w, `{"acceso":true,"rol":"`+strings.Repeat("x", maximoRespuesta)+`"}`)
		},
	}
	app := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.Header.Get("Authorization") != "Bearer el-token" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		respuestas[r.URL.Path](w)
	}))
	defer app.Close()
	consultor := NuevoConsultor(true)

	con, err := consultor.Preguntar(context.Background(), app.URL+"/con", "el-token")
	if err != nil || con.Estado != ConAcceso || con.Rol != "Jefa deárea" {
		t.Fatalf("con acceso: %+v, %v", con, err)
	}
	sin, err := consultor.Preguntar(context.Background(), app.URL+"/sin", "el-token")
	if err != nil || sin.Estado != SinAcceso || sin.Rol != "" {
		t.Fatalf("sin acceso: %+v, %v", sin, err)
	}
	for _, ruta := range []string{"/sin-campo", "/html", "/error", "/redirige", "/enorme"} {
		if _, err := consultor.Preguntar(context.Background(), app.URL+ruta, "el-token"); !errors.Is(err, ErrRespuestaInvalida) {
			t.Errorf("%s: se esperaba respuesta inválida, se obtuvo %v", ruta, err)
		}
	}
	if _, err := consultor.Preguntar(context.Background(), app.URL+"/con", "otro-token"); !errors.Is(err, ErrRespuestaInvalida) {
		t.Errorf("un 401 de la app debe ser respuesta inválida: %v", err)
	}
}

func TestLimpiarRolAcotaElLargo(t *testing.T) {
	if largo := len([]rune(limpiarRol(strings.Repeat("ñ", 200)))); largo != largoMaximoRol {
		t.Fatalf("largo = %d", largo)
	}
}

func TestCacheDeAccesos(t *testing.T) {
	reloj := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	cache := NuevaCacheDeAccesos()
	cache.ahora = func() time.Time { return reloj }

	cache.Guardar(1, 10, 100, Acceso{Estado: ConAcceso, Rol: "Jefa"})
	cache.Guardar(1, 10, 200, Acceso{Estado: Indisponible})
	if acceso, hay := cache.Buscar(1, 10, 100); !hay || acceso.Rol != "Jefa" {
		t.Fatalf("no se encontró lo guardado: %+v", acceso)
	}
	for _, ajeno := range [][3]int64{{2, 10, 100}, {1, 11, 100}, {1, 10, 101}} {
		if _, hay := cache.Buscar(ajeno[0], ajeno[1], ajeno[2]); hay {
			t.Errorf("la caché entregó el acceso de otro tenant, usuario o app: %v", ajeno)
		}
	}

	reloj = reloj.Add(vigenciaIndisponible)
	if _, hay := cache.Buscar(1, 10, 200); hay {
		t.Error("una app no disponible debe volver a consultarse pronto")
	}
	if _, hay := cache.Buscar(1, 10, 100); !hay {
		t.Error("el acceso confirmado venció antes de tiempo")
	}
	reloj = reloj.Add(vigenciaAcceso)
	if _, hay := cache.Buscar(1, 10, 100); hay {
		t.Error("el acceso no venció")
	}

	for i := range int64(maximoEnCache + 10) {
		cache.Guardar(1, i, 1, Acceso{Estado: SinAcceso})
	}
	if len(cache.entradas) > maximoEnCache {
		t.Fatalf("la caché creció sin límite: %d", len(cache.entradas))
	}
}
