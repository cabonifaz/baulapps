// Package acceso reúne lo necesario para iniciar sesión: contraseñas (argon2id), códigos
// de acceso de un solo uso, sesiones y verificación en dos pasos (TOTP).
package acceso

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/crypto/argon2"

	"github.com/cabonifaz/baulapps/internal/bd"
	"github.com/cabonifaz/baulapps/internal/tenants"
)

// Parámetros argon2id recomendados por OWASP (19 MiB, 2 pasadas, 1 hilo).
const (
	argonMemoriaKiB = 19 * 1024
	argonPasadas    = 2
	argonHilos      = 1
	argonLargoSal   = 16
	argonLargoLlave = 32

	// LargoMaximoClave evita que una contraseña gigante consuma CPU.
	LargoMaximoClave = 128
)

// Cada hash usa 19 MiB: se calculan de uno en uno para respetar el límite de memoria.
var turnoArgon = make(chan struct{}, 1)

// hashSenuelo se verifica cuando el correo no existe, para que la respuesta tarde lo
// mismo que con un correo real.
var hashSenuelo = mustHash("contraseña-señuelo-que-nadie-usa")

func mustHash(clave string) string {
	hash, err := HashClave(clave)
	if err != nil {
		panic(err)
	}
	return hash
}

// HashClave devuelve el hash argon2id de la contraseña en formato PHC.
func HashClave(clave string) (string, error) {
	sal := make([]byte, argonLargoSal)
	if _, err := rand.Read(sal); err != nil {
		return "", fmt.Errorf("generar sal: %w", err)
	}
	llave := derivar(clave, sal, argonMemoriaKiB, argonPasadas, argonHilos, argonLargoLlave)
	return fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s", argon2.Version, argonMemoriaKiB, argonPasadas, argonHilos,
		base64.RawStdEncoding.EncodeToString(sal), base64.RawStdEncoding.EncodeToString(llave)), nil
}

func derivar(clave string, sal []byte, memoria, pasadas uint32, hilos uint8, largo uint32) []byte {
	turnoArgon <- struct{}{}
	defer func() { <-turnoArgon }()
	return argon2.IDKey([]byte(clave), sal, pasadas, memoria, hilos, largo)
}

// hashPHC son las partes de un hash argon2id ya validadas.
type hashPHC struct {
	memoria, pasadas uint32
	hilos            uint8
	sal, llave       []byte
}

// leerHash separa un hash PHC. Los límites impiden que un hash manipulado en la base
// dispare un cálculo enorme.
func leerHash(hash string) (hashPHC, bool) {
	var (
		h       hashPHC
		version int
	)
	partes := strings.Split(hash, "$")
	if len(partes) != 6 || partes[1] != "argon2id" {
		return h, false
	}
	if _, err := fmt.Sscanf(partes[2], "v=%d", &version); err != nil || version != argon2.Version {
		return h, false
	}
	if _, err := fmt.Sscanf(partes[3], "m=%d,t=%d,p=%d", &h.memoria, &h.pasadas, &h.hilos); err != nil {
		return h, false
	}
	var errSal, errLlave error
	h.sal, errSal = base64.RawStdEncoding.DecodeString(partes[4])
	h.llave, errLlave = base64.RawStdEncoding.DecodeString(partes[5])
	return h, errSal == nil && errLlave == nil && h.dentroDeLimites()
}

func (h hashPHC) dentroDeLimites() bool {
	return h.memoria <= 64*1024 && h.pasadas <= 10 && h.hilos >= 1 && h.hilos <= 4 &&
		len(h.llave) > 0 && len(h.llave) <= 64
}

// VerificarClave compara la contraseña con un hash PHC en tiempo constante. Un hash
// vacío o mal formado nunca coincide.
func VerificarClave(clave, hash string) bool {
	h, valido := leerHash(hash)
	if !valido || len(clave) > LargoMaximoClave {
		return false
	}
	obtenida := derivar(clave, h.sal, h.memoria, h.pasadas, h.hilos, uint32(len(h.llave))) // #nosec G115 -- largo acotado a 64
	return subtle.ConstantTimeCompare(obtenida, h.llave) == 1
}

// VerificarSenuelo gasta el mismo tiempo que una verificación real y siempre falla.
func VerificarSenuelo(clave string) {
	_ = VerificarClave(clave, hashSenuelo)
}

// ValidarClave comprueba la contraseña nueva contra la política del tenant.
func ValidarClave(clave string, politica tenants.Seguridad) error {
	mayuscula, numero, simbolo := clasesDe(clave)
	switch {
	case utf8.RuneCountInString(clave) < politica.ClaveLongitudMinima:
		return bd.NuevoErrorNegocio("CLAVE_MUY_CORTA")
	case len(clave) > LargoMaximoClave:
		return bd.NuevoErrorNegocio("CLAVE_MUY_LARGA")
	case politica.ClaveRequiereMayuscula && !mayuscula:
		return bd.NuevoErrorNegocio("CLAVE_SIN_MAYUSCULA")
	case politica.ClaveRequiereNumero && !numero:
		return bd.NuevoErrorNegocio("CLAVE_SIN_NUMERO")
	case politica.ClaveRequiereSimbolo && !simbolo:
		return bd.NuevoErrorNegocio("CLAVE_SIN_SIMBOLO")
	}
	return nil
}

// clasesDe indica qué tipos de caracteres contiene la contraseña.
func clasesDe(clave string) (mayuscula, numero, simbolo bool) {
	for _, letra := range clave {
		switch {
		case unicode.IsUpper(letra):
			mayuscula = true
		case unicode.IsDigit(letra):
			numero = true
		case unicode.IsPunct(letra) || unicode.IsSymbol(letra):
			simbolo = true
		}
	}
	return mayuscula, numero, simbolo
}
