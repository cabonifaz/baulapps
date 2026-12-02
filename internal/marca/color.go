// Package marca gestiona la identidad visual de cada tenant: colores, imágenes y tema.
package marca

import (
	"encoding/hex"
	"math"
	"strings"

	"github.com/cabonifaz/baulapps/internal/bd"
)

// Umbrales de contraste WCAG 2.1 nivel AA.
const (
	contrasteTexto      = 4.5 // texto normal (criterio 1.4.3)
	contrasteComponente = 3.0 // componentes de interfaz (criterio 1.4.11)
)

// Colores fijos de la interfaz contra los que se mide la marca.
const (
	colorFondo       = "#FFFFFF"
	colorTextoClaro  = "#FFFFFF"
	colorTextoOscuro = "#000000" // negro puro: garantiza 4.5:1 con uno de los dos
)

// Color es un color sRGB opaco.
type Color struct {
	R, G, B uint8
}

// ParsearColor acepta únicamente el formato #RRGGBB.
func ParsearColor(texto string) (Color, bool) {
	if len(texto) != 7 || texto[0] != '#' {
		return Color{}, false
	}
	crudo, err := hex.DecodeString(texto[1:])
	if err != nil {
		return Color{}, false
	}
	return Color{R: crudo[0], G: crudo[1], B: crudo[2]}, true
}

// Hex devuelve el color como #RRGGBB en mayúsculas.
func (c Color) Hex() string {
	return "#" + strings.ToUpper(hex.EncodeToString([]byte{c.R, c.G, c.B}))
}

// luminancia relativa según WCAG 2.1.
func (c Color) luminancia() float64 {
	return 0.2126*canalLineal(c.R) + 0.7152*canalLineal(c.G) + 0.0722*canalLineal(c.B)
}

func canalLineal(valor uint8) float64 {
	v := float64(valor) / 255
	if v <= 0.04045 {
		return v / 12.92
	}
	return math.Pow((v+0.055)/1.055, 2.4)
}

// Contraste devuelve la razón de contraste WCAG entre dos colores (de 1 a 21).
func Contraste(a, b Color) float64 {
	clara, oscura := a.luminancia(), b.luminancia()
	if clara < oscura {
		clara, oscura = oscura, clara
	}
	return (clara + 0.05) / (oscura + 0.05)
}

// TextoSobre elige el color de texto (claro u oscuro) que mejor contrasta sobre un fondo.
// Uno de los dos siempre supera 4.5:1.
func TextoSobre(fondo Color) string {
	claro, _ := ParsearColor(colorTextoClaro)
	oscuro, _ := ParsearColor(colorTextoOscuro)
	if Contraste(fondo, claro) >= Contraste(fondo, oscuro) {
		return colorTextoClaro
	}
	return colorTextoOscuro
}

// ValidarPaleta comprueba formato y contraste WCAG AA de los tres colores de marca:
//   - primario: se usa como texto y enlaces sobre el fondo, exige 4.5:1.
//   - secundario y acento: se usan como fondo de paneles y botones, exigen 3:1 contra
//     el fondo de la página; el texto sobre ellos se elige solo con TextoSobre.
func ValidarPaleta(primario, secundario, acento string) error {
	fondo, _ := ParsearColor(colorFondo)
	reglas := []struct {
		valor  string
		minimo float64
		codigo string
	}{
		{primario, contrasteTexto, "MARCA_CONTRASTE_PRIMARIO"},
		{secundario, contrasteComponente, "MARCA_CONTRASTE_SECUNDARIO"},
		{acento, contrasteComponente, "MARCA_CONTRASTE_ACENTO"},
	}
	for _, regla := range reglas {
		color, ok := ParsearColor(regla.valor)
		if !ok {
			return bd.NuevoErrorNegocio("MARCA_COLOR_INVALIDO")
		}
		if Contraste(color, fondo) < regla.minimo {
			return bd.NuevoErrorNegocio(regla.codigo)
		}
	}
	return nil
}
