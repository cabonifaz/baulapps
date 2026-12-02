package acceso

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"strings"
)

// Alfabeto de 32 símbolos sin los que más se confunden al dictarlos (0, O, 1, I).
const alfabetoCodigo = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"

const (
	largoCodigo = 16
	largoSesion = 32

	// MinutosCodigo es la vigencia de un código de acceso: 24 horas.
	MinutosCodigo = 24 * 60
)

// NuevoCodigo genera un código de acceso de un solo uso (80 bits) con el formato
// XXXX-XXXX-XXXX-XXXX y devuelve también el sha256 que se guarda en la base.
func NuevoCodigo() (texto, hash string) {
	azar := make([]byte, largoCodigo)
	_, _ = rand.Read(azar) // crypto/rand.Read nunca devuelve error.
	var b strings.Builder
	for i, octeto := range azar {
		if i > 0 && i%4 == 0 {
			b.WriteByte('-')
		}
		b.WriteByte(alfabetoCodigo[octeto&31])
	}
	return b.String(), HashCodigo(b.String())
}

// HashCodigo normaliza lo que escribió el usuario (mayúsculas, sin guiones ni espacios)
// y devuelve su sha256 en hexadecimal.
func HashCodigo(texto string) string {
	limpio := strings.NewReplacer("-", "", " ", "").Replace(strings.ToUpper(strings.TrimSpace(texto)))
	return sha256Hex(limpio)
}

// NuevaSesion genera un identificador de sesión aleatorio (256 bits) para la cookie y
// el sha256 que se guarda en la base.
func NuevaSesion() (id, hash string) {
	azar := make([]byte, largoSesion)
	_, _ = rand.Read(azar)
	id = base64.RawURLEncoding.EncodeToString(azar)
	return id, HashSesion(id)
}

// HashSesion devuelve el sha256 del identificador que llegó en la cookie.
func HashSesion(id string) string { return sha256Hex(id) }

func sha256Hex(texto string) string {
	suma := sha256.Sum256([]byte(texto))
	return hex.EncodeToString(suma[:])
}
