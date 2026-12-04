package apps

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"net"
	"net/http"
	"net/netip"
	"strings"
	"sync"
	"syscall"
	"time"
	"unicode"
)

// Resultado de preguntarle a una app por el acceso de una persona.
const (
	ConAcceso    = "con"
	SinAcceso    = "sin"
	Indisponible = "indisponible" // la app no respondió o respondió algo inválido
)

const (
	esperaConsulta       = 5 * time.Second
	maximoRespuesta      = 4 << 10 // 4 KiB: la respuesta es un JSON mínimo
	largoMaximoRol       = 80
	vigenciaAcceso       = 3 * time.Minute
	vigenciaIndisponible = 30 * time.Second
	maximoEnCache        = 5000
)

// Acceso es lo que una app respondió sobre una persona.
type Acceso struct {
	Estado string
	Rol    string
}

// ErrRespuestaInvalida indica que la app respondió, pero no con el formato acordado.
var ErrRespuestaInvalida = errors.New("la app no respondió con el formato esperado")

var errDestinoProhibido = errors.New("la dirección apunta a una red interna")

// redesProhibidas completa lo que netip.Addr no clasifica como privado o local.
var redesProhibidas = []netip.Prefix{
	netip.MustParsePrefix("0.0.0.0/8"),
	netip.MustParsePrefix("100.64.0.0/10"), // CGNAT
	netip.MustParsePrefix("192.0.0.0/24"),
	netip.MustParsePrefix("198.18.0.0/15"),
	netip.MustParsePrefix("240.0.0.0/4"),
	netip.MustParsePrefix("64:ff9b::/96"), // NAT64
}

// Consultor hace las solicitudes salientes hacia las apps. Como las direcciones las
// escribe una persona, el consultor se niega a conectar con redes internas (SSRF): lo
// decide sobre la IP ya resuelta, justo antes de conectar.
type Consultor struct {
	cliente *http.Client
}

// NuevoConsultor crea el consultor. redInterna solo debe ser true en desarrollo y pruebas.
func NuevoConsultor(redInterna bool) *Consultor {
	marcador := &net.Dialer{Timeout: esperaConsulta}
	if !redInterna {
		marcador.Control = rechazarRedInterna
	}
	transporte := &http.Transport{
		Proxy:                  nil,
		DialContext:            marcador.DialContext,
		TLSHandshakeTimeout:    esperaConsulta,
		ResponseHeaderTimeout:  esperaConsulta,
		MaxIdleConns:           4,
		MaxIdleConnsPerHost:    1,
		IdleConnTimeout:        30 * time.Second,
		MaxResponseHeaderBytes: 8 << 10,
	}
	return &Consultor{cliente: &http.Client{
		Transport: transporte,
		Timeout:   esperaConsulta + time.Second,
		// Una redirección podría llevar el token a otro servidor: no se siguen.
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}}
}

func rechazarRedInterna(_, direccion string, _ syscall.RawConn) error {
	puerto, err := netip.ParseAddrPort(direccion)
	if err != nil || !IPPublica(puerto.Addr()) {
		return errDestinoProhibido
	}
	return nil
}

// IPPublica indica si la dirección está fuera de las redes internas y reservadas.
func IPPublica(ip netip.Addr) bool {
	ip = ip.Unmap()
	if !ip.IsValid() || ip.IsLoopback() || ip.IsPrivate() || ip.IsUnspecified() || ip.IsMulticast() ||
		ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() || ip.IsInterfaceLocalMulticast() {
		return false
	}
	for _, red := range redesProhibidas {
		if red.Contains(ip) {
			return false
		}
	}
	return true
}

type respuestaDeAcceso struct {
	Acceso *bool  `json:"acceso"`
	Rol    string `json:"rol"`
}

// Preguntar envía el token de servicio a la dirección de consulta de la app y lee su
// respuesta: 200 con {"acceso": true|false, "rol": "..."}.
func (c *Consultor) Preguntar(ctx context.Context, urlAcceso, token string) (Acceso, error) {
	solicitud, err := http.NewRequestWithContext(ctx, http.MethodPost, urlAcceso, http.NoBody)
	if err != nil {
		return Acceso{}, fmt.Errorf("preparar consulta de acceso: %w", err)
	}
	solicitud.Header.Set("Authorization", "Bearer "+token)
	solicitud.Header.Set("Accept", "application/json")
	solicitud.Header.Set("User-Agent", "Baul")

	respuesta, err := c.cliente.Do(solicitud)
	if err != nil {
		return Acceso{}, fmt.Errorf("consultar acceso: %w", err)
	}
	defer func() { _ = respuesta.Body.Close() }()

	if respuesta.StatusCode != http.StatusOK {
		return Acceso{}, fmt.Errorf("%w: estado %d", ErrRespuestaInvalida, respuesta.StatusCode)
	}
	if tipo, _, _ := mime.ParseMediaType(respuesta.Header.Get("Content-Type")); tipo != "application/json" {
		return Acceso{}, fmt.Errorf("%w: tipo de contenido %q", ErrRespuestaInvalida, tipo)
	}
	cuerpo, err := io.ReadAll(io.LimitReader(respuesta.Body, maximoRespuesta+1))
	if err != nil || len(cuerpo) > maximoRespuesta {
		return Acceso{}, fmt.Errorf("%w: cuerpo ilegible o demasiado grande", ErrRespuestaInvalida)
	}
	var datos respuestaDeAcceso
	if err := json.Unmarshal(cuerpo, &datos); err != nil || datos.Acceso == nil {
		return Acceso{}, fmt.Errorf("%w: falta el campo acceso", ErrRespuestaInvalida)
	}
	if !*datos.Acceso {
		return Acceso{Estado: SinAcceso}, nil
	}
	return Acceso{Estado: ConAcceso, Rol: limpiarRol(datos.Rol)}, nil
}

// limpiarRol deja el rol como texto de una línea y largo acotado: viene de otro sistema.
func limpiarRol(rol string) string {
	limpio := strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return -1
		}
		return r
	}, strings.TrimSpace(rol))
	if letras := []rune(limpio); len(letras) > largoMaximoRol {
		limpio = string(letras[:largoMaximoRol])
	}
	return limpio
}

type claveDeAcceso struct {
	tenantID, usuarioID, appID int64
}

type accesoGuardado struct {
	acceso Acceso
	vence  time.Time
}

// CacheDeAccesos recuerda por pocos minutos lo que respondió cada app, para no
// consultarla en cada carga del baúl. Vive en memoria y tiene tamaño acotado.
type CacheDeAccesos struct {
	mu       sync.Mutex
	entradas map[claveDeAcceso]accesoGuardado
	ahora    func() time.Time
}

// NuevaCacheDeAccesos crea la caché vacía.
func NuevaCacheDeAccesos() *CacheDeAccesos {
	return &CacheDeAccesos{entradas: make(map[claveDeAcceso]accesoGuardado), ahora: time.Now}
}

// Buscar devuelve el acceso guardado si aún está vigente.
func (c *CacheDeAccesos) Buscar(tenantID, usuarioID, appID int64) (Acceso, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	guardado, hay := c.entradas[claveDeAcceso{tenantID, usuarioID, appID}]
	if !hay || !c.ahora().Before(guardado.vence) {
		return Acceso{}, false
	}
	return guardado.acceso, true
}

// Guardar recuerda una respuesta. Una app que no respondió se vuelve a consultar pronto.
func (c *CacheDeAccesos) Guardar(tenantID, usuarioID, appID int64, acceso Acceso) {
	vigencia := vigenciaAcceso
	if acceso.Estado == Indisponible {
		vigencia = vigenciaIndisponible
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if len(c.entradas) >= maximoEnCache {
		c.hacerLugar()
	}
	c.entradas[claveDeAcceso{tenantID, usuarioID, appID}] = accesoGuardado{acceso: acceso, vence: c.ahora().Add(vigencia)}
}

// hacerLugar descarta lo vencido; si aun así no hay espacio, vacía la caché.
func (c *CacheDeAccesos) hacerLugar() {
	ahora := c.ahora()
	for clave, guardado := range c.entradas {
		if !ahora.Before(guardado.vence) {
			delete(c.entradas, clave)
		}
	}
	if len(c.entradas) >= maximoEnCache {
		clear(c.entradas)
	}
}
