package marca

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/cabonifaz/baulapps/internal/bd"
)

func TestParsearColor(t *testing.T) {
	validos := map[string]Color{"#000000": {0, 0, 0}, "#FFFFFF": {255, 255, 255}, "#1f3a5f": {31, 58, 95}}
	for texto, esperado := range validos {
		if c, ok := ParsearColor(texto); !ok || c != esperado {
			t.Errorf("%s: %+v, %v", texto, c, ok)
		}
	}
	for _, texto := range []string{"", "#FFF", "FFFFFF", "#GGGGGG", "#1234567", "red", "#12 456", "#000;}x"} {
		if _, ok := ParsearColor(texto); ok {
			t.Errorf("%q no debería aceptarse", texto)
		}
	}
	if hex := (Color{31, 58, 95}).Hex(); hex != "#1F3A5F" {
		t.Errorf("Hex = %s", hex)
	}
}

func TestContrasteSegunWCAG(t *testing.T) {
	negro, blanco := Color{0, 0, 0}, Color{255, 255, 255}
	if c := Contraste(negro, blanco); math.Abs(c-21) > 0.01 {
		t.Errorf("negro/blanco = %.2f, se esperaba 21", c)
	}
	if c := Contraste(blanco, blanco); math.Abs(c-1) > 0.001 {
		t.Errorf("blanco/blanco = %.2f, se esperaba 1", c)
	}
	if Contraste(negro, blanco) != Contraste(blanco, negro) {
		t.Error("el contraste no debe depender del orden")
	}
	// #767676 es el gris más claro que cumple AA (4.54:1) sobre blanco.
	if c := Contraste(Color{0x76, 0x76, 0x76}, blanco); c < 4.5 || c > 4.6 {
		t.Errorf("#767676/blanco = %.2f", c)
	}
}

func TestTextoSobreSiempreCumpleAA(t *testing.T) {
	for r := 0; r <= 255; r += 15 {
		for g := 0; g <= 255; g += 15 {
			for b := 0; b <= 255; b += 15 {
				fondo := Color{uint8(r), uint8(g), uint8(b)}
				texto, _ := ParsearColor(TextoSobre(fondo))
				if Contraste(fondo, texto) < contrasteTexto {
					t.Fatalf("texto %s sobre %s no cumple AA", texto.Hex(), fondo.Hex())
				}
			}
		}
	}
}

func TestValidarPaleta(t *testing.T) {
	casos := []struct {
		primario, secundario, acento, codigo string
	}{
		{PrimarioPorDefecto, SecundarioPorDefecto, AcentoPorDefecto, ""},
		{"#767676", "#949494", "#949494", ""},
		{"#777777", SecundarioPorDefecto, AcentoPorDefecto, "MARCA_CONTRASTE_PRIMARIO"},
		{PrimarioPorDefecto, "#959595", AcentoPorDefecto, "MARCA_CONTRASTE_SECUNDARIO"},
		{PrimarioPorDefecto, SecundarioPorDefecto, "#FFFFFF", "MARCA_CONTRASTE_ACENTO"},
		{"azul", SecundarioPorDefecto, AcentoPorDefecto, "MARCA_COLOR_INVALIDO"},
	}
	for _, caso := range casos {
		err := ValidarPaleta(caso.primario, caso.secundario, caso.acento)
		codigo, _ := bd.CodigoNegocio(err)
		if codigo != caso.codigo {
			t.Errorf("%s %s %s: código %q, se esperaba %q", caso.primario, caso.secundario, caso.acento, codigo, caso.codigo)
		}
	}
}

func lienzo(ancho, alto int) image.Image {
	img := image.NewRGBA(image.Rect(0, 0, ancho, alto))
	for y := range alto {
		for x := range ancho {
			img.Set(x, y, color.RGBA{R: uint8(x), G: uint8(y), B: 120, A: 255})
		}
	}
	return img
}

func pngDe(t *testing.T, ancho, alto int) []byte {
	t.Helper()
	var salida bytes.Buffer
	if err := png.Encode(&salida, lienzo(ancho, alto)); err != nil {
		t.Fatal(err)
	}
	return salida.Bytes()
}

func TestProcesarImagenAceptaYRecodifica(t *testing.T) {
	var jpg bytes.Buffer
	if err := jpeg.Encode(&jpg, lienzo(64, 64), nil); err != nil {
		t.Fatal(err)
	}
	webp, err := base64.StdEncoding.DecodeString("UklGRhoAAABXRUJQVlA4TA0AAAAvAAAAEAcQERGIiP4HAA==")
	if err != nil {
		t.Fatal(err)
	}
	entradas := map[string][]byte{"png": pngDe(t, 64, 64), "jpeg": jpg.Bytes(), "webp": webp}
	for formato, datos := range entradas {
		t.Run(formato, func(t *testing.T) {
			img, err := ProcesarImagen(TipoIcono, datos)
			if err != nil {
				t.Fatalf("ProcesarImagen: %v", err)
			}
			if !bytes.HasPrefix(img.Contenido, []byte("\x89PNG\r\n\x1a\n")) {
				t.Fatal("la salida siempre debe ser PNG")
			}
			if len(img.SHA256) != 64 || img.Ancho != img.Alto || img.Tipo != TipoIcono {
				t.Fatalf("metadatos inesperados: %+v", img)
			}
			if _, err := png.Decode(bytes.NewReader(img.Contenido)); err != nil {
				t.Fatalf("la salida no es un PNG válido: %v", err)
			}
		})
	}
}

func TestProcesarImagenEliminaMetadatos(t *testing.T) {
	original := pngDe(t, 16, 16)
	// Inserta un bloque tEXt con contenido activo justo después de la cabecera IHDR.
	bloque := []byte("\x00\x00\x00\x1ctEXtComment\x00<script>alert(1)</script>\x00\x00\x00\x00")
	conMetadatos := append(append(append([]byte{}, original[:33]...), bloque...), original[33:]...)

	img, err := ProcesarImagen(TipoLogo, conMetadatos)
	if err != nil {
		// Si el decodificador rechaza el bloque, el archivo tampoco entra: también es seguro.
		return
	}
	if bytes.Contains(img.Contenido, []byte("script")) {
		t.Fatal("la re-codificación debe eliminar los metadatos del archivo original")
	}
}

func TestProcesarImagenRechaza(t *testing.T) {
	casos := []struct {
		nombre, tipo string
		datos        []byte
		codigo       string
	}{
		{"svg", TipoLogo, []byte(`<svg xmlns="http://www.w3.org/2000/svg"></svg>`), "IMAGEN_FORMATO_INVALIDO"},
		{"gif", TipoLogo, []byte("GIF89a\x01\x00\x01\x00"), "IMAGEN_FORMATO_INVALIDO"},
		{"bmp", TipoLogo, []byte("BM\x00\x00\x00\x00"), "IMAGEN_FORMATO_INVALIDO"},
		{"cabecera png con basura", TipoLogo, []byte("\x89PNG\r\n\x1a\n<script>"), "IMAGEN_FORMATO_INVALIDO"},
		{"riff que no es webp", TipoLogo, []byte("RIFF\x00\x00\x00\x00WAVEfmt "), "IMAGEN_FORMATO_INVALIDO"},
		{"vacía", TipoLogo, nil, "IMAGEN_PESO_INVALIDO"},
		{"más de 512 KB", TipoLogo, make([]byte, PesoMaximoImagen+1), "IMAGEN_PESO_INVALIDO"},
		{"tipo desconocido", "fondo", pngDe(t, 8, 8), "IMAGEN_TIPO_INVALIDO"},
		{"demasiado alta", TipoLogo, pngDe(t, 8, 1025), "IMAGEN_DIMENSIONES_INVALIDAS"},
		{"ícono rectangular", TipoIcono, pngDe(t, 32, 16), "IMAGEN_DEBE_SER_CUADRADA"},
		{"favicon rectangular", TipoFavicon, pngDe(t, 16, 32), "IMAGEN_DEBE_SER_CUADRADA"},
	}
	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			_, err := ProcesarImagen(caso.tipo, caso.datos)
			if codigo, _ := bd.CodigoNegocio(err); codigo != caso.codigo {
				t.Fatalf("código %q (%v), se esperaba %q", codigo, err, caso.codigo)
			}
		})
	}
	if _, err := ProcesarImagen(TipoLogo, pngDe(t, 300, 80)); err != nil {
		t.Fatalf("un logo rectangular es válido: %v", err)
	}
}

type fuenteFalsa struct {
	llamadas int
	marca    Marca
	fallo    error
}

func (f *fuenteFalsa) Obtener(_ context.Context, _ int64, estado string) (Marca, error) {
	f.llamadas++
	if estado != EstadoPublicada {
		return Marca{}, errors.New("la caché solo debe pedir la marca publicada")
	}
	return f.marca, f.fallo
}

func TestCacheDeMarca(t *testing.T) {
	fuente := &fuenteFalsa{marca: Marca{Primario: "#111111", Version: 3}}
	reloj := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	cache := NuevaCache(fuente, time.Minute)
	cache.ahora = func() time.Time { return reloj }
	ctx := context.Background()

	for range 3 {
		if m, err := cache.Publicada(ctx, 7); err != nil || m.Version != 3 {
			t.Fatalf("Publicada: %+v, %v", m, err)
		}
	}
	if fuente.llamadas != 1 {
		t.Fatalf("llamadas = %d, se esperaba 1", fuente.llamadas)
	}
	if _, err := cache.Publicada(ctx, 8); err != nil || fuente.llamadas != 2 {
		t.Fatalf("cada tenant tiene su propia entrada: llamadas = %d, %v", fuente.llamadas, err)
	}

	fuente.marca.Version = 4
	cache.Invalidar(7)
	if m, _ := cache.Publicada(ctx, 7); m.Version != 4 {
		t.Fatalf("tras invalidar debe leerse la marca nueva: %+v", m)
	}
	reloj = reloj.Add(2 * time.Minute)
	antes := fuente.llamadas
	_, _ = cache.Publicada(ctx, 7)
	if fuente.llamadas != antes+1 {
		t.Fatal("al caducar debe volver a consultar")
	}

	fuente.fallo = errors.New("sin conexión")
	cache.Invalidar(7)
	if _, err := cache.Publicada(ctx, 7); err == nil {
		t.Fatal("se esperaba el error de la fuente")
	}
}

func TestCSSSoloEscribeColoresValidados(t *testing.T) {
	css := CSS(Marca{Primario: "#0b3d2e", Secundario: "#F5F5F5", Acento: "#000;}body{display:none"})
	esperados := []string{
		"--color-primario:#0B3D2E;", "--color-sobre-primario:#FFFFFF;",
		"--color-secundario:#F5F5F5;", "--color-sobre-secundario:#000000;",
		"--color-acento:" + AcentoPorDefecto + ";",
	}
	for _, fragmento := range esperados {
		if !strings.Contains(css, fragmento) {
			t.Errorf("el CSS no contiene %q: %s", fragmento, css)
		}
	}
	if strings.Contains(css, "display") || strings.Count(css, "}") != 1 {
		t.Fatalf("un color inválido no debe llegar al CSS: %s", css)
	}
}

func TestETagYComparacionDeMarcas(t *testing.T) {
	a := Marca{Primario: "#111111", Version: 1, Logo: "abc"}
	b := a
	b.Version = 9
	if !a.IgualA(b) {
		t.Error("la versión no cuenta al comparar borrador y publicada")
	}
	b.Logo = ""
	if a.IgualA(b) {
		t.Error("una imagen distinta es un cambio")
	}
	if ETag(a) == ETag(Marca{Version: 2}) || ETag(a) != `"tema-1"` {
		t.Errorf("ETag inesperado: %s", ETag(a))
	}
	if a.HuellaImagen(TipoLogo) != "abc" || a.HuellaImagen(TipoIcono) != "" || a.HuellaImagen("otro") != "" {
		t.Error("HuellaImagen devuelve valores inesperados")
	}
}
