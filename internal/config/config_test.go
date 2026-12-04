package config

import (
	"log/slog"
	"os"
	"path/filepath"
	"testing"
)

func TestCargarUsaValoresPorDefecto(t *testing.T) {
	for _, clave := range []string{"BAUL_ARCHIVO_ENV", "BAUL_ENTORNO", "PORT", "BAUL_DOMINIO_BASE",
		"BAUL_PROXIES_CONFIABLES", "BAUL_LOG_NIVEL", "BAUL_LIMITE_POR_SEGUNDO", "BAUL_LIMITE_RAFAGA"} {
		t.Setenv(clave, "")
	}
	cfg, err := Cargar()
	if err != nil {
		t.Fatalf("Cargar: %v", err)
	}
	if cfg.Entorno != "local" || cfg.Puerto != "8080" || cfg.ProxiesConfiables != 0 ||
		cfg.NivelLog != slog.LevelInfo || cfg.LimitePorSegundo != 20 || cfg.LimiteRafaga != 40 {
		t.Fatalf("valores por defecto inesperados: %+v", cfg)
	}
	if cfg.EsProduccion() {
		t.Fatal("el entorno local no debe considerarse producción")
	}
}

func TestCargarNormalizaDominioBase(t *testing.T) {
	t.Setenv("BAUL_ARCHIVO_ENV", "")
	t.Setenv("BAUL_DOMINIO_BASE", " .Baul.Ejemplo.COM. ")
	cfg, err := Cargar()
	if err != nil {
		t.Fatalf("Cargar: %v", err)
	}
	if cfg.DominioBase != "baul.ejemplo.com" {
		t.Fatalf("dominio base = %q", cfg.DominioBase)
	}
}

func TestCargarRechazaValoresInvalidos(t *testing.T) {
	casos := map[string]string{
		"PORT":                    "abc",
		"BAUL_PROXIES_CONFIABLES": "99",
		"BAUL_LOG_NIVEL":          "ruidoso",
		"BAUL_LIMITE_POR_SEGUNDO": "0",
		"BAUL_LIMITE_RAFAGA":      "-1",
	}
	for clave, valor := range casos {
		t.Run(clave, func(t *testing.T) {
			t.Setenv("BAUL_ARCHIVO_ENV", "")
			t.Setenv(clave, valor)
			if _, err := Cargar(); err == nil {
				t.Fatalf("se esperaba error con %s=%s", clave, valor)
			}
		})
	}
}

func TestCargarArchivoNoPisaVariablesDefinidas(t *testing.T) {
	ruta := filepath.Join(t.TempDir(), "prueba.env")
	contenido := "# comentario\nBAUL_PRUEBA_NUEVA=desde-archivo\nBAUL_PRUEBA_EXISTENTE=desde-archivo\n"
	if err := os.WriteFile(ruta, []byte(contenido), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("BAUL_PRUEBA_EXISTENTE", "desde-entorno")
	t.Setenv("BAUL_PRUEBA_NUEVA", "")
	_ = os.Unsetenv("BAUL_PRUEBA_NUEVA")

	if err := CargarArchivo(ruta); err != nil {
		t.Fatalf("CargarArchivo: %v", err)
	}
	if got := os.Getenv("BAUL_PRUEBA_NUEVA"); got != "desde-archivo" {
		t.Errorf("variable nueva = %q", got)
	}
	if got := os.Getenv("BAUL_PRUEBA_EXISTENTE"); got != "desde-entorno" {
		t.Errorf("variable existente fue pisada: %q", got)
	}
}

func TestCargarArchivoRechazaLineaInvalida(t *testing.T) {
	ruta := filepath.Join(t.TempDir(), "mala.env")
	if err := os.WriteFile(ruta, []byte("sin-signo-igual\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := CargarArchivo(ruta); err == nil {
		t.Fatal("se esperaba error por línea inválida")
	}
}

func TestURLPublica(t *testing.T) {
	casos := []struct {
		nombre, entorno, url, esperada string
		falla                          bool
	}{
		{"local sin definir usa la del proceso", "local", "", "http://127.0.0.1:8080", false},
		{"local admite http", "local", "http://baul.local:8080/", "http://baul.local:8080", false},
		{"en producción puede faltar para migrar", "prod", "", "", false},
		{"producción exige https", "prod", "http://baul.ejemplo.com", "", true},
		{"producción con https", "staging", "https://baul.ejemplo.com/", "https://baul.ejemplo.com", false},
		{"no admite ruta", "prod", "https://baul.ejemplo.com/t/acme", "", true},
		{"no admite otros esquemas", "local", "ftp://baul.ejemplo.com", "", true},
		{"no admite texto suelto", "local", "baul", "", true},
	}
	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			t.Setenv("BAUL_ARCHIVO_ENV", "")
			t.Setenv("PORT", "8080")
			t.Setenv("BAUL_ENTORNO", caso.entorno)
			t.Setenv("BAUL_URL_PUBLICA", caso.url)
			cfg, err := Cargar()
			if (err != nil) != caso.falla {
				t.Fatalf("error = %v, se esperaba falla = %v", err, caso.falla)
			}
			if err == nil && cfg.URLPublica != caso.esperada {
				t.Fatalf("URLPublica = %q, se esperaba %q", cfg.URLPublica, caso.esperada)
			}
		})
	}
}
