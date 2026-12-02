package middleware

import "net/http"

const politicaContenido = "default-src 'none'; script-src 'self'; style-src 'self'; img-src 'self'; " +
	"font-src 'self'; connect-src 'self'; form-action 'self'; frame-ancestors 'none'; base-uri 'none'"

// CabecerasSeguridad añade las cabeceras exigidas por las reglas del proyecto.
// HSTS solo se envía cuando el entorno se sirve por HTTPS.
func CabecerasSeguridad(conHSTS bool) func(http.Handler) http.Handler {
	return func(siguiente http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			c := w.Header()
			c.Set("Content-Security-Policy", politicaContenido)
			c.Set("X-Frame-Options", "DENY")
			c.Set("X-Content-Type-Options", "nosniff")
			c.Set("Referrer-Policy", "same-origin")
			c.Set("Cross-Origin-Opener-Policy", "same-origin")
			c.Set("Cross-Origin-Resource-Policy", "same-origin")
			c.Set("Permissions-Policy", "camera=(), microphone=(), geolocation=(), payment=()")
			c.Set("Cache-Control", "no-store")
			if conHSTS {
				c.Set("Strict-Transport-Security", "max-age=63072000; includeSubDomains")
			}
			siguiente.ServeHTTP(w, r)
		})
	}
}

// LimitarCuerpo rechaza cuerpos de solicitud mayores al tamaño indicado.
func LimitarCuerpo(maxBytes int64) func(http.Handler) http.Handler {
	return func(siguiente http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			r.Body = http.MaxBytesReader(w, r.Body, maxBytes)
			siguiente.ServeHTTP(w, r)
		})
	}
}
