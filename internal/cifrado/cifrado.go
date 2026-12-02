// Package cifrado protege con AES-256-GCM los secretos que se guardan en la base de
// datos (secretos TOTP y, más adelante, llaves de firma). La llave maestra solo vive en
// una variable de entorno.
package cifrado

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
)

const largoLlave = 32

// ErrIlegible indica que el dato no se pudo abrir: fue alterado, pertenece a otro
// contexto o se cifró con otra llave.
var ErrIlegible = errors.New("dato cifrado ilegible")

// Caja cifra y descifra con la llave maestra.
type Caja struct {
	aead cipher.AEAD
}

// Nueva crea la caja a partir de la llave maestra en base64 (32 bytes).
func Nueva(llaveBase64 string) (*Caja, error) {
	llave, err := base64.StdEncoding.DecodeString(llaveBase64)
	if err != nil || len(llave) != largoLlave {
		return nil, errors.New("la llave maestra debe ser base64 de 32 bytes")
	}
	bloque, err := aes.NewCipher(llave)
	if err != nil {
		return nil, fmt.Errorf("preparar AES: %w", err)
	}
	aead, err := cipher.NewGCM(bloque)
	if err != nil {
		return nil, fmt.Errorf("preparar GCM: %w", err)
	}
	return &Caja{aead: aead}, nil
}

// Sellar cifra el dato. El contexto (p. ej. "mfa:tenant:usuario") queda atado al
// resultado: un dato copiado a otra fila no se puede abrir.
func (c *Caja) Sellar(plano []byte, contexto string) []byte {
	nonce := make([]byte, c.aead.NonceSize())
	_, _ = rand.Read(nonce) // crypto/rand.Read nunca devuelve error.
	return c.aead.Seal(nonce, nonce, plano, []byte(contexto))
}

// Abrir descifra un dato sellado con el mismo contexto.
func (c *Caja) Abrir(sellado []byte, contexto string) ([]byte, error) {
	largoNonce := c.aead.NonceSize()
	if len(sellado) < largoNonce+c.aead.Overhead() {
		return nil, ErrIlegible
	}
	plano, err := c.aead.Open(nil, sellado[:largoNonce], sellado[largoNonce:], []byte(contexto))
	if err != nil {
		return nil, ErrIlegible
	}
	return plano, nil
}
