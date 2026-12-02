package servidor

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/cabonifaz/baulapps/internal/bd"
)

func TestTextoNegocio(t *testing.T) {
	if texto, ok := textoNegocio(bd.NuevoErrorNegocio("TENANT_RUC_INVALIDO")); !ok || texto != "El RUC debe tener 11 dígitos." {
		t.Fatalf("código conocido: %q, %v", texto, ok)
	}
	if texto, ok := textoNegocio(bd.NuevoErrorNegocio("CODIGO_SIN_TRADUCIR")); !ok || texto != mensajeNegocioGenerico {
		t.Fatalf("código desconocido: %q, %v", texto, ok)
	}
	if strings.Contains(mensajeNegocioGenerico, "CODIGO") {
		t.Fatal("el mensaje genérico no debe exponer códigos internos")
	}
	if _, ok := textoNegocio(errors.New("Error 1045: Access denied for user 'x'")); ok {
		t.Fatal("un error técnico nunca se muestra como mensaje de negocio")
	}
}

// Cada código que un SP o la aplicación pueden señalar debe tener su mensaje para el usuario.
func TestTodosLosCodigosDeNegocioTienenMensaje(t *testing.T) {
	patron := regexp.MustCompile(`(?:MESSAGE_TEXT = '|NuevoErrorNegocio\(")([A-Z_]+)`)
	for _, carpeta := range []string{"../../db/migrations", "../marca", "../tenants", "../acceso", "../usuarios", "."} {
		entradas, err := os.ReadDir(carpeta)
		if err != nil {
			t.Fatal(err)
		}
		for _, entrada := range entradas {
			if strings.HasSuffix(entrada.Name(), "_test.go") {
				continue
			}
			contenido, err := os.ReadFile(carpeta + "/" + entrada.Name())
			if err != nil {
				t.Fatal(err)
			}
			for _, hallazgo := range patron.FindAllStringSubmatch(string(contenido), -1) {
				if _, ok := mensajesNegocio[hallazgo[1]]; !ok {
					t.Errorf("%s: el código %s no tiene mensaje en mensajesNegocio", entrada.Name(), hallazgo[1])
				}
			}
		}
	}
}

func TestAvisoSoloAceptaClavesConocidas(t *testing.T) {
	conocida := httptest.NewRequest(http.MethodGet, "/x?aviso=guardado", nil)
	if aviso(conocida) != "Los cambios se guardaron." {
		t.Fatalf("aviso conocido: %q", aviso(conocida))
	}
	inyectada := httptest.NewRequest(http.MethodGet, "/x?aviso="+url.QueryEscape("<script>alert(1)</script>"), nil)
	if aviso(inyectada) != "" {
		t.Fatal("un aviso desconocido no debe mostrarse")
	}
}

func TestNuevaPaginacion(t *testing.T) {
	casos := []struct {
		pagina, total, anterior, siguiente int
	}{
		{1, 0, 0, 0},
		{1, tamanoPagina, 0, 0},
		{1, tamanoPagina + 1, 0, 2},
		{2, tamanoPagina + 1, 1, 0},
		{3, tamanoPagina * 10, 2, 4},
	}
	for _, caso := range casos {
		p := nuevaPaginacion(caso.pagina, caso.total)
		if p.Anterior != caso.anterior || p.Siguiente != caso.siguiente {
			t.Errorf("página %d de %d: %+v", caso.pagina, caso.total, p)
		}
	}
}

func TestLecturaDeParametros(t *testing.T) {
	r := httptest.NewRequest(http.MethodPost, "/x?pagina=7",
		strings.NewReader("numero=42&texto=abc&casilla=1"))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	if numeroDePagina(r) != 7 || entero(r, "numero") != 42 || entero(r, "texto") != 0 || entero(r, "ausente") != 0 {
		t.Fatal("lectura de números inesperada")
	}
	if !marcado(r, "casilla") || marcado(r, "otra") {
		t.Fatal("lectura de casillas inesperada")
	}
	for _, mala := range []string{"/x?pagina=0", "/x?pagina=-3", "/x?pagina=abc", "/x?pagina=99999999", "/x"} {
		if numeroDePagina(httptest.NewRequest(http.MethodGet, mala, nil)) != 1 {
			t.Errorf("%s debe caer en la página 1", mala)
		}
	}
	if estadoDeLectura(&http.MaxBytesError{Limit: 1}) != http.StatusRequestEntityTooLarge ||
		estadoDeLectura(errors.New("otro")) != http.StatusBadRequest {
		t.Fatal("estadoDeLectura inesperado")
	}
}

func TestTextoValidoRechazaBytesQueNoSonUTF8(t *testing.T) {
	if !textoValido(url.Values{"nombre": {"María Ñandú", ""}}) {
		t.Fatal("el texto UTF-8 debe aceptarse")
	}
	if textoValido(url.Values{"nombre": {"Mar\xeda"}}) {
		t.Fatal("un valor en Latin-1 debe rechazarse")
	}
}
