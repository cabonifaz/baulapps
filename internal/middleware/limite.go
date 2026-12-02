package middleware

import (
	"net/http"
	"sync"
	"time"
)

const maxClavesLimitador = 50_000

// Limitador aplica un límite de solicitudes por clave con el algoritmo de cubo de
// fichas, en memoria (el monolito corre en una sola instancia).
type Limitador struct {
	porSegundo float64
	rafaga     float64
	ahora      func() time.Time

	mu    sync.Mutex
	cubos map[string]*cubo
}

type cubo struct {
	fichas float64
	visto  time.Time
}

// NuevoLimitador permite `rafaga` solicitudes seguidas y repone `porSegundo` fichas por segundo.
func NuevoLimitador(porSegundo float64, rafaga int) *Limitador {
	return &Limitador{
		porSegundo: porSegundo,
		rafaga:     float64(rafaga),
		ahora:      time.Now,
		cubos:      make(map[string]*cubo),
	}
}

// Permitir consume una ficha de la clave; devuelve false si no quedan.
func (l *Limitador) Permitir(clave string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()

	ahora := l.ahora()
	c, existe := l.cubos[clave]
	if !existe {
		if len(l.cubos) >= maxClavesLimitador && !l.liberar(ahora) {
			return false // Sin espacio: se rechaza antes que crecer sin límite.
		}
		c = &cubo{fichas: l.rafaga, visto: ahora}
		l.cubos[clave] = c
	}
	c.fichas = min(l.rafaga, c.fichas+ahora.Sub(c.visto).Seconds()*l.porSegundo)
	c.visto = ahora
	if c.fichas < 1 {
		return false
	}
	c.fichas--
	return true
}

// liberar elimina los cubos que ya se habrían rellenado por completo.
func (l *Limitador) liberar(ahora time.Time) bool {
	relleno := time.Duration(l.rafaga / l.porSegundo * float64(time.Second))
	for clave, c := range l.cubos {
		if ahora.Sub(c.visto) >= relleno {
			delete(l.cubos, clave)
		}
	}
	return len(l.cubos) < maxClavesLimitador
}

// LimitarPorIP responde 429 cuando una IP supera el límite.
func LimitarPorIP(limitador *Limitador, paginas PaginasError) func(http.Handler) http.Handler {
	return func(siguiente http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if !limitador.Permitir(SolicitudDe(r.Context()).IP) {
				w.Header().Set("Retry-After", "1")
				paginas.Error(w, r, http.StatusTooManyRequests)
				return
			}
			siguiente.ServeHTTP(w, r)
		})
	}
}
