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

func TestAccesoLocalSoloEnEntornoLocal(t *testing.T) {
	t.Setenv("BAUL_ARCHIVO_ENV", "")
	t.Setenv("BAUL_ACCESO_LOCAL", "1")
	for _, entorno := range []string{"staging", "preprod", "prod", "test"} {
		t.Setenv("BAUL_ENTORNO", entorno)
		if _, err := Cargar(); err == nil {
			t.Fatalf("el acceso local debe rechazarse en %s", entorno)
		}
	}
	t.Setenv("BAUL_ENTORNO", "local")
	if cfg, err := Cargar(); err != nil || !cfg.AccesoLocal {
		t.Fatalf("en local debe aceptarse: %+v, %v", cfg, err)
	}
	t.Setenv("BAUL_ACCESO_LOCAL", "")
	if cfg, _ := Cargar(); cfg.AccesoLocal {
		t.Fatal("sin la variable el acceso local debe estar apagado")
	}
}
