package marca

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"
)

const maxEntradasCache = 512

// Fuente obtiene la marca de un tenant.
type Fuente interface {
	Obtener(ctx context.Context, tenantID int64, estado string) (Marca, error)
}

// Cache mantiene en memoria la marca publicada de cada tenant (solo colores, texto y
// huellas; nunca los bytes de las imágenes) para no consultar MySQL en cada pantalla.
type Cache struct {
	fuente   Fuente
	vigencia time.Duration
	ahora    func() time.Time

	mu       sync.Mutex
	entradas map[int64]entradaCache
}

type entradaCache struct {
	marca  Marca
	caduca time.Time
}

// NuevaCache envuelve una fuente con una caché de la vigencia indicada.
func NuevaCache(fuente Fuente, vigencia time.Duration) *Cache {
	return &Cache{fuente: fuente, vigencia: vigencia, ahora: time.Now, entradas: make(map[int64]entradaCache)}
}

// Publicada devuelve la marca visible del tenant.
func (c *Cache) Publicada(ctx context.Context, tenantID int64) (Marca, error) {
	c.mu.Lock()
	entrada, ok := c.entradas[tenantID]
	c.mu.Unlock()
	if ok && c.ahora().Before(entrada.caduca) {
		return entrada.marca, nil
	}

	marca, err := c.fuente.Obtener(ctx, tenantID, EstadoPublicada)
	if err != nil {
		return Marca{}, err
	}
	c.mu.Lock()
	if len(c.entradas) >= maxEntradasCache {
		clear(c.entradas)
	}
	c.entradas[tenantID] = entradaCache{marca: marca, caduca: c.ahora().Add(c.vigencia)}
	c.mu.Unlock()
	return marca, nil
}

// Invalidar olvida la marca de un tenant; se llama al publicar.
func (c *Cache) Invalidar(tenantID int64) {
	c.mu.Lock()
	delete(c.entradas, tenantID)
	c.mu.Unlock()
}

// CSS genera la hoja de tema del tenant: solo variables de color. Cada valor se vuelve a
// validar como #RRGGBB antes de escribirse, así que nada externo llega al CSS.
func CSS(m Marca) string {
	var css strings.Builder
	css.WriteString(":root{")
	escribirColor(&css, "primario", m.Primario, PrimarioPorDefecto)
	escribirColor(&css, "secundario", m.Secundario, SecundarioPorDefecto)
	escribirColor(&css, "acento", m.Acento, AcentoPorDefecto)
	css.WriteString("}\n")
	return css.String()
}

func escribirColor(css *strings.Builder, nombre, valor, porDefecto string) {
	color, ok := ParsearColor(valor)
	if !ok {
		color, _ = ParsearColor(porDefecto)
	}
	fmt.Fprintf(css, "--color-%s:%s;--color-sobre-%s:%s;", nombre, color.Hex(), nombre, TextoSobre(color))
}

// ETag devuelve el validador HTTP del tema publicado.
func ETag(m Marca) string {
	return fmt.Sprintf(`"tema-%d"`, m.Version)
}
