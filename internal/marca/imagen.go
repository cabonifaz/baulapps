package marca

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"image"
	"image/jpeg"
	"image/png"

	"golang.org/x/image/webp"

	"github.com/cabonifaz/baulapps/internal/bd"
)

// Tipos de imagen de la marca.
const (
	TipoLogo    = "logo"
	TipoIcono   = "icono"
	TipoFavicon = "favicon"
)

// Límites de las imágenes de marca.
const (
	PesoMaximoImagen = 512 << 10 // 512 KB, tanto al subir como ya re-codificada
	ladoMaximoImagen = 1024
)

// procesando limita a una imagen a la vez: decodificar puede ocupar varios MiB y el
// proceso corre con GOMEMLIMIT=64MiB.
var procesando = make(chan struct{}, 1)

// Imagen es una imagen de marca ya validada y re-codificada a PNG.
type Imagen struct {
	Tipo      string
	Contenido []byte
	SHA256    string
	Ancho     int
	Alto      int
}

// TipoImagenValido indica si el tipo es uno de los tres admitidos.
func TipoImagenValido(tipo string) bool {
	return tipo == TipoLogo || tipo == TipoIcono || tipo == TipoFavicon
}

// ProcesarImagen valida una imagen subida y la re-codifica a PNG. Solo acepta PNG, JPEG
// y WebP identificados por sus bytes iniciales (nunca por nombre ni Content-Type), con lo
// que SVG y cualquier otro formato quedan fuera. Re-codificar elimina metadatos y
// cualquier contenido incrustado.
func ProcesarImagen(tipo string, datos []byte) (Imagen, error) {
	if !TipoImagenValido(tipo) {
		return Imagen{}, bd.NuevoErrorNegocio("IMAGEN_TIPO_INVALIDO")
	}
	if len(datos) == 0 || len(datos) > PesoMaximoImagen {
		return Imagen{}, bd.NuevoErrorNegocio("IMAGEN_PESO_INVALIDO")
	}
	decodificar, leerMedidas := decodificadorPara(datos)
	if decodificar == nil {
		return Imagen{}, bd.NuevoErrorNegocio("IMAGEN_FORMATO_INVALIDO")
	}

	medidas, err := leerMedidas(bytes.NewReader(datos))
	if err != nil {
		return Imagen{}, bd.NuevoErrorNegocio("IMAGEN_FORMATO_INVALIDO")
	}
	if err := validarMedidas(tipo, medidas.Width, medidas.Height); err != nil {
		return Imagen{}, err
	}

	procesando <- struct{}{}
	defer func() { <-procesando }()

	decodificada, err := decodificar(bytes.NewReader(datos))
	if err != nil {
		return Imagen{}, bd.NuevoErrorNegocio("IMAGEN_FORMATO_INVALIDO")
	}
	var salida bytes.Buffer
	codificador := png.Encoder{CompressionLevel: png.BestCompression}
	if err := codificador.Encode(&salida, decodificada); err != nil {
		return Imagen{}, bd.NuevoErrorNegocio("IMAGEN_FORMATO_INVALIDO")
	}
	if salida.Len() > PesoMaximoImagen {
		return Imagen{}, bd.NuevoErrorNegocio("IMAGEN_PESO_INVALIDO")
	}
	huella := sha256.Sum256(salida.Bytes())
	return Imagen{
		Tipo:      tipo,
		Contenido: salida.Bytes(),
		SHA256:    hex.EncodeToString(huella[:]),
		Ancho:     medidas.Width,
		Alto:      medidas.Height,
	}, nil
}

type (
	funcionDecodificar func(*bytes.Reader) (image.Image, error)
	funcionMedidas     func(*bytes.Reader) (image.Config, error)
)

// decodificadorPara elige el decodificador según los bytes mágicos del archivo.
func decodificadorPara(datos []byte) (funcionDecodificar, funcionMedidas) {
	switch {
	case bytes.HasPrefix(datos, []byte("\x89PNG\r\n\x1a\n")):
		return func(r *bytes.Reader) (image.Image, error) { return png.Decode(r) },
			func(r *bytes.Reader) (image.Config, error) { return png.DecodeConfig(r) }
	case bytes.HasPrefix(datos, []byte("\xff\xd8\xff")):
		return func(r *bytes.Reader) (image.Image, error) { return jpeg.Decode(r) },
			func(r *bytes.Reader) (image.Config, error) { return jpeg.DecodeConfig(r) }
	case len(datos) >= 12 && bytes.Equal(datos[:4], []byte("RIFF")) && bytes.Equal(datos[8:12], []byte("WEBP")):
		return func(r *bytes.Reader) (image.Image, error) { return webp.Decode(r) },
			func(r *bytes.Reader) (image.Config, error) { return webp.DecodeConfig(r) }
	}
	return nil, nil
}

func validarMedidas(tipo string, ancho, alto int) error {
	if ancho < 1 || alto < 1 || ancho > ladoMaximoImagen || alto > ladoMaximoImagen {
		return bd.NuevoErrorNegocio("IMAGEN_DIMENSIONES_INVALIDAS")
	}
	if tipo != TipoLogo && ancho != alto {
		return bd.NuevoErrorNegocio("IMAGEN_DEBE_SER_CUADRADA")
	}
	return nil
}
