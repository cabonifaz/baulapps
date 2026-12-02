package servidor

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/cabonifaz/baulapps/internal/acceso"
	"github.com/cabonifaz/baulapps/internal/config"
)

func TestCookieDeSesionSegunEntorno(t *testing.T) {
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	for entorno, segura := range map[string]bool{"prod": true, "preprod": true, "staging": true, "local": false, "test": false} {
		s := &Servidor{cfg: config.Config{Entorno: entorno}}
		cookie := s.cookie(r, "valor", 0)
		if cookie.Secure != segura || !cookie.HttpOnly || cookie.SameSite != http.SameSiteLaxMode || cookie.Path != "/" {
			t.Errorf("%s: cookie inesperada %+v", entorno, cookie)
		}
		if cookie.MaxAge != 0 || !cookie.Expires.IsZero() {
			t.Errorf("%s: la cookie debe durar lo que la sesión del navegador", entorno)
		}
	}
	borrada := (&Servidor{cfg: config.Config{Entorno: "prod"}}).cookie(r, "", -1)
	if borrada.MaxAge >= 0 || borrada.Value != "" {
		t.Errorf("la cookie de borrado debe vencer de inmediato: %+v", borrada)
	}
}

func TestPasoPendienteDeLaSesion(t *testing.T) {
	faltaCodigo := sesionActual{Sesion: acceso.Sesion{MFAActivo: true}}
	faltaConfigurar := sesionActual{Sesion: acceso.Sesion{MFAObligatorio: true}}
	if faltaCodigo.pasoPendiente() != rutaCodigoMFA || faltaConfigurar.pasoPendiente() != rutaConfigurarMFA {
		t.Fatal("el paso pendiente no corresponde al estado de la sesión")
	}
	if _, hay := sesionDe(context.Background()); hay {
		t.Fatal("un contexto vacío no tiene sesión")
	}
}

func TestRecursosDeMarcaNoConsultanLaSesion(t *testing.T) {
	for ruta, esperado := range map[string]bool{
		"/tema.css": true, "/marca/logo": true, "/": false, "/usuarios": false, "/marcas": false, "/configuracion/marca": false,
	} {
		if esRecursoDeMarca(ruta) != esperado {
			t.Errorf("%s: se esperaba %v", ruta, esperado)
		}
	}
}

func TestMotivoDeRechazo(t *testing.T) {
	hash, err := acceso.HashClave("Clave-Correcta-2026")
	if err != nil {
		t.Fatal(err)
	}
	activo := acceso.Candidato{UsuarioID: 1, Hash: hash, PuedeIngresar: true}
	bloqueado := acceso.Candidato{UsuarioID: 1, Hash: hash, PuedeIngresar: false}
	casos := []struct {
		nombre    string
		candidato acceso.Candidato
		existe    bool
		clave     string
		rechaza   bool
	}{
		{"contraseña correcta", activo, true, "Clave-Correcta-2026", false},
		{"contraseña incorrecta", activo, true, "otra", true},
		{"correo desconocido", acceso.Candidato{}, false, "Clave-Correcta-2026", true},
		{"cuenta bloqueada con la contraseña correcta", bloqueado, true, "Clave-Correcta-2026", true},
		{"usuario sin contraseña", acceso.Candidato{UsuarioID: 2, PuedeIngresar: true}, true, "", true},
	}
	for _, caso := range casos {
		if motivo := motivoDeRechazo(caso.candidato, caso.existe, caso.clave); (motivo != "") != caso.rechaza {
			t.Errorf("%s: motivo %q", caso.nombre, motivo)
		}
	}
}
