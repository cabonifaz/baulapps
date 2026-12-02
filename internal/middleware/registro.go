package middleware

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"log/slog"
	"net/http"
	"runtime/debug"
	"time"
)

type respuestaObservada struct {
	http.ResponseWriter
	estado int
	bytes  int
}

func (r *respuestaObservada) WriteHeader(estado int) {
	if r.estado == 0 {
		r.estado = estado
	}
	r.ResponseWriter.WriteHeader(estado)
}

func (r *respuestaObservada) Write(datos []byte) (int, error) {
	if r.estado == 0 {
		r.estado = http.StatusOK
	}
	n, err := r.ResponseWriter.Write(datos)
	r.bytes += n
	return n, err
}

func (r *respuestaObservada) Unwrap() http.ResponseWriter { return r.ResponseWriter }

// Registrar asigna un identificador a la solicitud y escribe un log estructurado
// al terminar. Solo registra la ruta: nunca la query, las cabeceras ni el cuerpo.
func Registrar(logger *slog.Logger, proxies int) func(http.Handler) http.Handler {
	return func(siguiente http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			inicio := time.Now()
			solicitud := &Solicitud{ID: nuevoID(), IP: IPCliente(r, proxies)}
			w.Header().Set("X-Request-Id", solicitud.ID)
			observada := &respuestaObservada{ResponseWriter: w}
			ctx := context.WithValue(r.Context(), claveSolicitud, solicitud)

			siguiente.ServeHTTP(observada, r.WithContext(ctx))

			logger.LogAttrs(ctx, nivelSegun(observada.estado), "solicitud",
				slog.String("id", solicitud.ID),
				slog.String("metodo", r.Method),
				slog.String("ruta", r.URL.Path),
				slog.Int("estado", observada.estado),
				slog.Int("bytes", observada.bytes),
				slog.Int64("duracion_ms", time.Since(inicio).Milliseconds()),
				slog.String("ip", solicitud.IP),
				slog.Int64("tenant_id", solicitud.TenantID),
			)
		})
	}
}

// Recuperar convierte un pánico en un error 500 genérico y deja el detalle en el log.
func Recuperar(logger *slog.Logger, paginas PaginasError) func(http.Handler) http.Handler {
	return func(siguiente http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			defer func() { //nolint:contextcheck // el contexto viaja dentro de r
				causa := recover()
				if causa == nil {
					return
				}
				if err, esError := causa.(error); esError && errors.Is(err, http.ErrAbortHandler) {
					panic(causa)
				}
				logger.ErrorContext(r.Context(), "pánico en handler",
					slog.String("id", SolicitudDe(r.Context()).ID),
					slog.Any("causa", causa),
					slog.String("pila", string(debug.Stack())),
				)
				paginas.Error(w, r, http.StatusInternalServerError)
			}()
			siguiente.ServeHTTP(w, r)
		})
	}
}

func nivelSegun(estado int) slog.Level {
	switch {
	case estado >= http.StatusInternalServerError:
		return slog.LevelError
	case estado == http.StatusForbidden, estado == http.StatusTooManyRequests:
		return slog.LevelWarn
	}
	return slog.LevelInfo
}

func nuevoID() string {
	var crudo [8]byte
	_, _ = rand.Read(crudo[:]) // crypto/rand.Read no falla desde Go 1.24.
	return hex.EncodeToString(crudo[:])
}
