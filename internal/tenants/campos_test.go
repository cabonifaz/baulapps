package tenants

import (
	"reflect"
	"strings"
	"testing"

	"github.com/cabonifaz/baulapps/internal/bd"
)

func TestOpcionesDesdeTexto(t *testing.T) {
	obtenidas := OpcionesDesdeTexto("  Ventas \r\n\r\nSoporte\n   \nÁrea técnica")
	if esperadas := []string{"Ventas", "Soporte", "Área técnica"}; !reflect.DeepEqual(obtenidas, esperadas) {
		t.Fatalf("opciones = %q", obtenidas)
	}
	if OpcionesDesdeTexto(" \n ") != nil {
		t.Fatal("un texto vacío no tiene opciones")
	}
	if texto := (Campo{Opciones: []string{"a", "b"}}).OpcionesTexto(); texto != "a\nb" {
		t.Fatalf("OpcionesTexto = %q", texto)
	}
}

func TestOpcionesJSON(t *testing.T) {
	vacias, err := opcionesJSON(nil)
	if err != nil || vacias.Valid {
		t.Fatalf("sin opciones debe enviarse NULL: %+v, %v", vacias, err)
	}
	con, err := opcionesJSON([]string{`con "comillas"`, "ñ"})
	if err != nil || con.String != `["con \"comillas\"","ñ"]` {
		t.Fatalf("json = %s, %v", con.String, err)
	}
	_, err = opcionesJSON([]string{strings.Repeat("ñ", 81)})
	if codigo, _ := bd.CodigoNegocio(err); codigo != "CAMPO_OPCIONES_INVALIDAS" {
		t.Fatalf("una opción de más de 80 caracteres debe rechazarse: %v", err)
	}
	if _, err := opcionesJSON([]string{strings.Repeat("ñ", 80)}); err != nil {
		t.Fatalf("80 caracteres es válido aunque ocupen más bytes: %v", err)
	}
}

func TestZonaHorariaValida(t *testing.T) {
	for _, zona := range []string{"America/Lima", "Europe/Madrid", "UTC"} {
		if !zonaHorariaValida(zona) {
			t.Errorf("%s debería ser válida", zona)
		}
	}
	for _, zona := range []string{"", "Local", "Marte/Olimpo", "../../etc/passwd", "America/Lima; DROP"} {
		if zonaHorariaValida(zona) {
			t.Errorf("%q debería ser inválida", zona)
		}
	}
}
