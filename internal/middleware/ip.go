package middleware

import (
	"net"
	"net/http"
	"strings"
)

// IPCliente obtiene la IP real del cliente. Con proxies=0 usa la conexión directa;
// con proxies=n toma la n-ésima IP desde la derecha de X-Forwarded-For, que es la
// única que no puede falsificar el cliente.
func IPCliente(r *http.Request, proxies int) string {
	directa, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		directa = r.RemoteAddr
	}
	if proxies <= 0 {
		return directa
	}
	cadena := strings.Split(strings.Join(r.Header.Values("X-Forwarded-For"), ","), ",")
	posicion := len(cadena) - proxies
	if posicion < 0 {
		return directa
	}
	candidata := strings.TrimSpace(cadena[posicion])
	if net.ParseIP(candidata) == nil {
		return directa
	}
	return candidata
}
