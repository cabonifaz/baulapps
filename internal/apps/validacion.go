package apps

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"net"
	"net/url"
	"strings"

	"github.com/cabonifaz/baulapps/internal/bd"
)

const (
	largoMaximoURL = 500
	// PrefijoSecreto permite reconocer un secreto de Baúl si aparece donde no debe.
	PrefijoSecreto = "baul_"
)

// NuevoClientID genera el identificador público de una app (32 caracteres hexadecimales).
func NuevoClientID() string {
	crudo := make([]byte, 16)
	_, _ = rand.Read(crudo) // crypto/rand no falla: si no hay entropía, detiene el proceso
	return hex.EncodeToString(crudo)
}

// NuevoSecreto genera un secreto de 256 bits y el sha256 que se guarda en la base.
func NuevoSecreto() (secreto, hash string) {
	crudo := make([]byte, 32)
	_, _ = rand.Read(crudo)
	secreto = PrefijoSecreto + base64.RawURLEncoding.EncodeToString(crudo)
	return secreto, HashSecreto(secreto)
}

// HashSecreto devuelve el sha256 en hexadecimal. Basta un hash simple porque el secreto
// es aleatorio de 256 bits: no se puede adivinar probando.
func HashSecreto(secreto string) string {
	suma := sha256.Sum256([]byte(secreto))
	return hex.EncodeToString(suma[:])
}

// LineasDeURIs convierte el texto de un formulario (una dirección por línea) en una lista.
func LineasDeURIs(texto string) []string {
	lista := []string{}
	for linea := range strings.SplitSeq(texto, "\n") {
		if linea = strings.TrimSpace(linea); linea != "" {
			lista = append(lista, linea)
		}
	}
	return lista
}

// Validar revisa las direcciones de una app antes de enviarla al stored procedure.
// httpLocal admite http:// hacia la propia máquina, solo para desarrollo y pruebas.
func Validar(a App, httpLocal bool) error {
	if !URLValida(a.URLInicio, httpLocal) {
		return bd.NuevoErrorNegocio("APP_URL_INICIO_INVALIDA")
	}
	if a.URLLogout != "" && !URLValida(a.URLLogout, httpLocal) {
		return bd.NuevoErrorNegocio("APP_URL_LOGOUT_INVALIDA")
	}
	if !URLValida(a.URLAcceso, httpLocal) {
		return bd.NuevoErrorNegocio("APP_URL_ACCESO_INVALIDA")
	}
	for _, uri := range a.RedirectURIs {
		if !URLValida(uri, httpLocal) {
			return bd.NuevoErrorNegocio("APP_REDIRECT_URI_INVALIDA")
		}
	}
	return nil
}

// URLValida exige una dirección https absoluta, en ASCII, sin usuario ni fragmento.
func URLValida(valor string, httpLocal bool) bool {
	if valor == "" || len(valor) > largoMaximoURL || !esASCIIVisible(valor) {
		return false
	}
	u, err := url.Parse(valor)
	if err != nil || !formaValida(u) || strings.Contains(valor, "#") {
		return false
	}
	switch u.Scheme {
	case "https":
		return true
	case "http":
		return httpLocal && esLocal(u.Hostname())
	default:
		return false
	}
}

// formaValida exige host y descarta usuario, contraseña y fragmento.
func formaValida(u *url.URL) bool {
	return u.Host != "" && u.Hostname() != "" && u.User == nil && u.Fragment == ""
}

func esASCIIVisible(valor string) bool {
	for i := range len(valor) {
		if valor[i] < '!' || valor[i] > '~' {
			return false
		}
	}
	return true
}

func esLocal(host string) bool {
	if host == "localhost" {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}
