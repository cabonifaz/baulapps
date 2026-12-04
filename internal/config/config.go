// Package config carga la configuración del monolito desde variables de entorno.
package config

import (
	"bufio"
	"errors"
	"fmt"
	"log/slog"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// Config reúne toda la configuración del proceso.
type Config struct {
	Entorno           string
	Puerto            string
	DSN               string
	DSNMigracion      string
	DominioBase       string
	ProxiesConfiables int
	NivelLog          slog.Level
	LimitePorSegundo  float64
	LimiteRafaga      int
	// LlaveMaestra (base64, 32 bytes) cifra los secretos guardados en la base de datos.
	LlaveMaestra string
	// LimiteAccesoPorMinuto acota por IP los intentos de login, MFA y recuperación.
	LimiteAccesoPorMinuto int
	// URLPublica es la dirección con la que el mundo llega a la plataforma (sin barra final).
	// Es el emisor (iss) de los tokens y la base de la dirección de las llaves públicas.
	URLPublica string
}

// Cargar lee las variables de entorno. Si BAUL_ARCHIVO_ENV apunta a un archivo
// KEY=VALUE (solo para desarrollo local), lo carga antes sin pisar variables ya definidas.
func Cargar() (Config, error) {
	if ruta := os.Getenv("BAUL_ARCHIVO_ENV"); ruta != "" {
		if err := CargarArchivo(ruta); err != nil {
			return Config{}, err
		}
	}

	cfg := Config{
		Entorno:      texto("BAUL_ENTORNO", "local"),
		Puerto:       texto("PORT", "8080"),
		DSN:          os.Getenv("DB_DSN"),
		DSNMigracion: os.Getenv("DB_DSN_MIGRACION"),
		DominioBase:  strings.ToLower(strings.Trim(os.Getenv("BAUL_DOMINIO_BASE"), ". ")),
		LlaveMaestra: strings.TrimSpace(os.Getenv("BAUL_LLAVE_MAESTRA")),
	}
	cfg.URLPublica = strings.TrimRight(texto("BAUL_URL_PUBLICA", ""), "/")

	var errProxies, errNivel, errTasa, errRafaga, errAcceso error
	cfg.ProxiesConfiables, errProxies = entero("BAUL_PROXIES_CONFIABLES", 0, 0, 5)
	cfg.NivelLog, errNivel = nivelLog(texto("BAUL_LOG_NIVEL", "info"))
	cfg.LimitePorSegundo, errTasa = decimal("BAUL_LIMITE_POR_SEGUNDO", 20, 0.1, 1000)
	cfg.LimiteRafaga, errRafaga = entero("BAUL_LIMITE_RAFAGA", 40, 1, 10000)
	cfg.LimiteAccesoPorMinuto, errAcceso = entero("BAUL_LIMITE_ACCESO_POR_MINUTO", 20, 1, 10000)

	if _, err := strconv.ParseUint(cfg.Puerto, 10, 16); err != nil {
		return Config{}, fmt.Errorf("PORT inválido: %q", cfg.Puerto)
	}
	if err := cfg.resolverURLPublica(); err != nil {
		return Config{}, err
	}
	return cfg, errors.Join(errProxies, errNivel, errTasa, errRafaga, errAcceso)
}

// EsProduccion indica si el proceso atiende tráfico real detrás de HTTPS.
func (c Config) EsProduccion() bool {
	return c.Entorno != "local" && c.Entorno != "test"
}

// CargarArchivo define las variables de un archivo KEY=VALUE que aún no existan en el entorno.
func CargarArchivo(ruta string) error {
	// La ruta la define el operador en BAUL_ARCHIVO_ENV, nunca un usuario.
	archivo, err := os.Open(filepath.Clean(ruta)) // #nosec G703
	if err != nil {
		return fmt.Errorf("abrir archivo de entorno: %w", err)
	}
	defer func() { _ = archivo.Close() }()

	lector := bufio.NewScanner(archivo)
	for lector.Scan() {
		linea := strings.TrimSpace(lector.Text())
		if linea == "" || strings.HasPrefix(linea, "#") {
			continue
		}
		clave, valor, ok := strings.Cut(linea, "=")
		if !ok {
			return fmt.Errorf("línea inválida en %s (se espera CLAVE=VALOR)", ruta)
		}
		clave = strings.TrimSpace(clave)
		if _, definida := os.LookupEnv(clave); definida {
			continue
		}
		if err := os.Setenv(clave, strings.TrimSpace(valor)); err != nil {
			return fmt.Errorf("definir %s: %w", clave, err)
		}
	}
	return lector.Err()
}

func texto(clave, porDefecto string) string {
	if valor := strings.TrimSpace(os.Getenv(clave)); valor != "" {
		return valor
	}
	return porDefecto
}

func entero(clave string, porDefecto, minimo, maximo int) (int, error) {
	crudo := strings.TrimSpace(os.Getenv(clave))
	if crudo == "" {
		return porDefecto, nil
	}
	valor, err := strconv.Atoi(crudo)
	if err != nil || valor < minimo || valor > maximo {
		return 0, fmt.Errorf("%s debe ser un entero entre %d y %d", clave, minimo, maximo)
	}
	return valor, nil
}

func decimal(clave string, porDefecto, minimo, maximo float64) (float64, error) {
	crudo := strings.TrimSpace(os.Getenv(clave))
	if crudo == "" {
		return porDefecto, nil
	}
	valor, err := strconv.ParseFloat(crudo, 64)
	if err != nil || valor < minimo || valor > maximo {
		return 0, fmt.Errorf("%s debe ser un número entre %g y %g", clave, minimo, maximo)
	}
	return valor, nil
}

func nivelLog(nombre string) (slog.Level, error) {
	switch strings.ToLower(nombre) {
	case "debug":
		return slog.LevelDebug, nil
	case "info":
		return slog.LevelInfo, nil
	case "warn":
		return slog.LevelWarn, nil
	case "error":
		return slog.LevelError, nil
	}
	return slog.LevelInfo, fmt.Errorf("BAUL_LOG_NIVEL inválido: %q (debug, info, warn o error)", nombre)
}

// resolverURLPublica valida la dirección pública (https en los ambientes reales). En local
// y en pruebas, si no se define, se usa la del propio proceso. En los demás ambientes
// puede faltar para migrar, pero el servidor no arranca sin ella.
func (c *Config) resolverURLPublica() error {
	if c.URLPublica == "" {
		if !c.EsProduccion() {
			c.URLPublica = "http://127.0.0.1:" + c.Puerto
		}
		return nil
	}
	direccion, err := url.Parse(c.URLPublica)
	if err != nil || direccion.Host == "" || direccion.Path != "" || direccion.RawQuery != "" || direccion.Fragment != "" {
		return fmt.Errorf("BAUL_URL_PUBLICA inválida: %q (se espera https://dominio, sin ruta)", c.URLPublica)
	}
	if direccion.Scheme != "https" && (c.EsProduccion() || direccion.Scheme != "http") {
		return fmt.Errorf("BAUL_URL_PUBLICA debe usar https: %q", c.URLPublica)
	}
	return nil
}
