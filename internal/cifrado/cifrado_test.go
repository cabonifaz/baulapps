package cifrado

import (
	"bytes"
	"encoding/base64"
	"errors"
	"testing"
)

func cajaDePrueba(t *testing.T, relleno byte) *Caja {
	t.Helper()
	caja, err := Nueva(base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{relleno}, 32)))
	if err != nil {
		t.Fatal(err)
	}
	return caja
}

func TestSellarYAbrir(t *testing.T) {
	caja := cajaDePrueba(t, 1)
	sellado := caja.Sellar([]byte("secreto"), "mfa:1:2")
	if bytes.Contains(sellado, []byte("secreto")) {
		t.Fatal("el dato sellado contiene el texto plano")
	}
	plano, err := caja.Abrir(sellado, "mfa:1:2")
	if err != nil || string(plano) != "secreto" {
		t.Fatalf("abrir: %q, %v", plano, err)
	}
	if bytes.Equal(sellado, caja.Sellar([]byte("secreto"), "mfa:1:2")) {
		t.Fatal("dos sellados del mismo dato deben ser distintos (nonce aleatorio)")
	}
}

func TestAbrirRechazaLoQueNoCorresponde(t *testing.T) {
	caja := cajaDePrueba(t, 1)
	sellado := caja.Sellar([]byte("secreto"), "mfa:1:2")
	alterado := append([]byte{}, sellado...)
	alterado[len(alterado)-1] ^= 1

	casos := map[string]func() ([]byte, error){
		"otro contexto": func() ([]byte, error) { return caja.Abrir(sellado, "mfa:1:3") },
		"otra llave":    func() ([]byte, error) { return cajaDePrueba(t, 2).Abrir(sellado, "mfa:1:2") },
		"alterado":      func() ([]byte, error) { return caja.Abrir(alterado, "mfa:1:2") },
		"muy corto":     func() ([]byte, error) { return caja.Abrir([]byte("abc"), "mfa:1:2") },
	}
	for nombre, abrir := range casos {
		if _, err := abrir(); !errors.Is(err, ErrIlegible) {
			t.Errorf("%s: se esperaba ErrIlegible, se obtuvo %v", nombre, err)
		}
	}
}

func TestNuevaExigeLlaveDe32Bytes(t *testing.T) {
	for _, llave := range []string{"", "no-es-base64!!", base64.StdEncoding.EncodeToString([]byte("corta"))} {
		if _, err := Nueva(llave); err == nil {
			t.Errorf("la llave %q debió rechazarse", llave)
		}
	}
}
