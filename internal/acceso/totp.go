package acceso

import (
	"bytes"
	"crypto/subtle"
	"fmt"
	"image/png"
	"net/url"
	"strings"
	"time"

	"github.com/pquerna/otp"
	"github.com/pquerna/otp/totp"
)

const (
	periodoTOTP = 30 // segundos
	ladoQR      = 220
)

var opcionesTOTP = totp.ValidateOpts{Period: periodoTOTP, Skew: 0, Digits: otp.DigitsSix, Algorithm: otp.AlgorithmSHA1}

// NuevoSecretoTOTP genera el secreto (base32) que el usuario carga en su app autenticadora.
func NuevoSecretoTOTP(emisor, cuenta string) (string, error) {
	llave, err := totp.Generate(totp.GenerateOpts{Issuer: emisor, AccountName: cuenta, Period: periodoTOTP})
	if err != nil {
		return "", fmt.Errorf("generar secreto TOTP: %w", err)
	}
	return llave.Secret(), nil
}

// PasoTOTP valida un código de 6 dígitos aceptando el intervalo actual y sus dos vecinos
// (±30 s de desfase de reloj). Devuelve el número de intervalo del código, que se guarda
// para que el mismo código no sirva dos veces.
func PasoTOTP(secreto, codigo string, ahora time.Time) (uint64, bool) {
	codigo = strings.ReplaceAll(strings.TrimSpace(codigo), " ", "")
	if len(codigo) != 6 {
		return 0, false
	}
	actual := ahora.Unix() / periodoTOTP
	for _, paso := range []int64{actual - 1, actual, actual + 1} {
		esperado, err := totp.GenerateCodeCustom(secreto, time.Unix(paso*periodoTOTP, 0), opcionesTOTP)
		if err != nil {
			return 0, false
		}
		if paso > 0 && subtle.ConstantTimeCompare([]byte(esperado), []byte(codigo)) == 1 {
			return uint64(paso), true
		}
	}
	return 0, false
}

// QRDeTOTP dibuja en PNG el código QR que la app autenticadora escanea.
func QRDeTOTP(emisor, cuenta, secreto string) ([]byte, error) {
	parametros := url.Values{"secret": {secreto}, "issuer": {emisor}, "period": {"30"}, "digits": {"6"}, "algorithm": {"SHA1"}}
	direccion := url.URL{Scheme: "otpauth", Host: "totp", Path: "/" + emisor + ":" + cuenta, RawQuery: parametros.Encode()}
	llave, err := otp.NewKeyFromURL(direccion.String())
	if err != nil {
		return nil, fmt.Errorf("armar dirección TOTP: %w", err)
	}
	imagen, err := llave.Image(ladoQR, ladoQR)
	if err != nil {
		return nil, fmt.Errorf("dibujar QR: %w", err)
	}
	var salida bytes.Buffer
	if err := png.Encode(&salida, imagen); err != nil {
		return nil, fmt.Errorf("codificar QR: %w", err)
	}
	return salida.Bytes(), nil
}
