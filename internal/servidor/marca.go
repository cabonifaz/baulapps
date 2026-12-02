package servidor

import (
	"errors"
	"io"
	"net/http"
	"strings"

	"github.com/cabonifaz/baulapps/internal/marca"
	"github.com/cabonifaz/baulapps/internal/middleware"
	"github.com/cabonifaz/baulapps/internal/vistas"
)

const (
	rutaMarca          = "/configuracion/marca"
	cacheImagenPublica = "public, max-age=300"
)

type imagenDeMarca struct {
	Tipo     string
	Etiqueta string
	Ayuda    string
	Ruta     string // "" si el borrador no tiene esta imagen
}

type datosMarca struct {
	Borrador   marca.Marca
	HayCambios bool
	Imagenes   []imagenDeMarca
}

// --- Pantalla de configuración ---

func (s *Servidor) verMarca(w http.ResponseWriter, r *http.Request) {
	borrador, err := s.marcas.Obtener(r.Context(), tenantID(r), marca.EstadoBorrador)
	if err != nil {
		s.errorInterno(w, r, err)
		return
	}
	s.mostrarMarca(w, r, http.StatusOK, borrador, "")
}

// mostrarMarca dibuja el formulario con los valores de `formulario` (lo guardado o lo
// que el usuario acaba de enviar) y las imágenes del borrador guardado.
func (s *Servidor) mostrarMarca(w http.ResponseWriter, r *http.Request, estado int, formulario marca.Marca, mensajeError string) {
	guardado, err := s.marcas.Obtener(r.Context(), tenantID(r), marca.EstadoBorrador)
	if err != nil {
		s.errorInterno(w, r, err)
		return
	}
	publicada, err := s.marcas.Obtener(r.Context(), tenantID(r), marca.EstadoPublicada)
	if err != nil {
		s.errorInterno(w, r, err)
		return
	}
	pagina := vistas.Pagina{Titulo: "Marca", Seccion: "marca", Aviso: aviso(r), Error: mensajeError}
	alcance, _ := middleware.AlcanceDe(r.Context())
	borrador := vistas.Pagina{Marca: &guardado, VistaPrevia: true, Prefijo: alcance.Prefijo}
	pagina.Datos = datosMarca{
		Borrador:   formulario,
		HayCambios: !guardado.IgualA(publicada),
		Imagenes: []imagenDeMarca{
			{marca.TipoLogo, "Logo", "Se muestra en la cabecera y en el login.", borrador.RutaImagen(marca.TipoLogo)},
			{marca.TipoIcono, "Ícono", "Cuadrado. Representa a la organización en espacios pequeños.", borrador.RutaImagen(marca.TipoIcono)},
			{marca.TipoFavicon, "Favicon", "Cuadrado. Aparece en la pestaña del navegador.", borrador.RutaImagen(marca.TipoFavicon)},
		},
	}
	s.vistas.Mostrar(w, r, estado, "config_marca", pagina)
}

func (s *Servidor) guardarBorradorMarca(w http.ResponseWriter, r *http.Request) {
	if !s.leerFormulario(w, r) {
		return
	}
	formulario := marca.Marca{
		Primario:   strings.ToUpper(strings.TrimSpace(r.PostFormValue("color_primario"))),
		Secundario: strings.ToUpper(strings.TrimSpace(r.PostFormValue("color_secundario"))),
		Acento:     strings.ToUpper(strings.TrimSpace(r.PostFormValue("color_acento"))),
		TextoLogin: strings.TrimSpace(r.PostFormValue("texto_login")),
	}
	err := s.marcas.GuardarBorrador(r.Context(), tenantID(r), actor(r), formulario)
	s.responderGuardado(w, r, err, rutaMarca, "borrador", func(mensaje string) {
		s.mostrarMarca(w, r, http.StatusUnprocessableEntity, formulario, mensaje)
	})
}

func (s *Servidor) publicarMarca(w http.ResponseWriter, r *http.Request) {
	err := s.marcas.Publicar(r.Context(), tenantID(r), actor(r))
	if err == nil {
		s.cacheMarca.Invalidar(tenantID(r))
	}
	s.responderGuardado(w, r, err, rutaMarca, "publicado", func(mensaje string) { s.reintentarMarca(w, r, mensaje) })
}

func (s *Servidor) descartarBorradorMarca(w http.ResponseWriter, r *http.Request) {
	err := s.marcas.DescartarBorrador(r.Context(), tenantID(r), actor(r))
	s.responderGuardado(w, r, err, rutaMarca, "descartado", func(mensaje string) { s.reintentarMarca(w, r, mensaje) })
}

// reintentarMarca vuelve a mostrar la pantalla con el borrador guardado y un mensaje de error.
func (s *Servidor) reintentarMarca(w http.ResponseWriter, r *http.Request, mensaje string) {
	borrador, err := s.marcas.Obtener(r.Context(), tenantID(r), marca.EstadoBorrador)
	if err != nil {
		s.errorInterno(w, r, err)
		return
	}
	s.mostrarMarca(w, r, http.StatusUnprocessableEntity, borrador, mensaje)
}

func (s *Servidor) subirImagenMarca(w http.ResponseWriter, r *http.Request) {
	datos, estado := leerArchivoSubido(r, "archivo")
	if estado != http.StatusOK {
		s.vistas.Error(w, r, estado)
		return
	}
	imagen, err := marca.ProcesarImagen(r.PathValue("tipo"), datos)
	if err == nil {
		err = s.marcas.GuardarImagen(r.Context(), tenantID(r), actor(r), imagen)
	}
	s.responderGuardado(w, r, err, rutaMarca, "imagen", func(mensaje string) { s.reintentarMarca(w, r, mensaje) })
}

// leerArchivoSubido extrae un archivo de un formulario multipart sin dejar temporales.
// Devuelve datos vacíos si no se eligió archivo: lo rechazará la validación de imagen.
func leerArchivoSubido(r *http.Request, campo string) ([]byte, int) {
	// El cuerpo ya viene acotado a maxCuerpo por middleware.LimitarCuerpo (MaxBytesReader).
	if err := r.ParseMultipartForm(maxCuerpo); err != nil { // #nosec G120
		return nil, estadoDeLectura(err)
	}
	defer func() { _ = r.MultipartForm.RemoveAll() }()

	archivo, _, err := r.FormFile(campo)
	if errors.Is(err, http.ErrMissingFile) {
		return nil, http.StatusOK
	}
	if err != nil {
		return nil, http.StatusBadRequest
	}
	defer func() { _ = archivo.Close() }()

	datos, err := io.ReadAll(io.LimitReader(archivo, marca.PesoMaximoImagen+1))
	if err != nil {
		return nil, http.StatusBadRequest
	}
	return datos, http.StatusOK
}

func (s *Servidor) quitarImagenMarca(w http.ResponseWriter, r *http.Request) {
	err := s.marcas.QuitarImagen(r.Context(), tenantID(r), actor(r), r.PathValue("tipo"))
	s.responderGuardado(w, r, err, rutaMarca, "sin-imagen", func(mensaje string) { s.reintentarMarca(w, r, mensaje) })
}

func (s *Servidor) vistaPreviaMarca(w http.ResponseWriter, r *http.Request) {
	borrador, err := s.marcas.Obtener(r.Context(), tenantID(r), marca.EstadoBorrador)
	if err != nil {
		s.errorInterno(w, r, err)
		return
	}
	s.vistas.Mostrar(w, r, http.StatusOK, "config_marca_vista_previa", vistas.Pagina{
		Titulo: "Vista previa de la marca", Seccion: "marca", VistaPrevia: true, Marca: &borrador, Datos: borrador,
	})
}

// --- Tema e imágenes ---

// temaPublicado sirve las variables de color del tenant con ETag: el navegador revalida
// en cada carga y recibe 304 mientras la marca no cambie.
func (s *Servidor) temaPublicado(w http.ResponseWriter, r *http.Request) {
	publicada, err := s.cacheMarca.Publicada(r.Context(), tenantID(r))
	if err != nil {
		s.errorInterno(w, r, err)
		return
	}
	etag := marca.ETag(publicada)
	w.Header().Set("ETag", etag)
	w.Header().Set("Cache-Control", "no-cache")
	if r.Header.Get("If-None-Match") == etag {
		w.WriteHeader(http.StatusNotModified)
		return
	}
	escribirCSS(w, marca.CSS(publicada))
}

func (s *Servidor) temaBorrador(w http.ResponseWriter, r *http.Request) {
	borrador, err := s.marcas.Obtener(r.Context(), tenantID(r), marca.EstadoBorrador)
	if err != nil {
		s.errorInterno(w, r, err)
		return
	}
	escribirCSS(w, marca.CSS(borrador))
}

func escribirCSS(w http.ResponseWriter, css string) {
	w.Header().Set("Content-Type", "text/css; charset=utf-8")
	// El CSS lo genera marca.CSS solo con colores #RRGGBB re-validados; se sirve como text/css con nosniff.
	_, _ = io.WriteString(w, css) // #nosec G705
}

// imagenPublicada sirve logo, ícono o favicon. Si el navegador ya tiene la versión
// vigente responde 304 sin consultar MySQL.
func (s *Servidor) imagenPublicada(w http.ResponseWriter, r *http.Request) {
	tipo := r.PathValue("tipo")
	publicada, err := s.cacheMarca.Publicada(r.Context(), tenantID(r))
	if err != nil {
		s.errorInterno(w, r, err)
		return
	}
	huella := publicada.HuellaImagen(tipo)
	if huella == "" {
		s.noEncontrado(w, r)
		return
	}
	w.Header().Set("ETag", `"`+huella+`"`)
	w.Header().Set("Cache-Control", cacheImagenPublica)
	if r.Header.Get("If-None-Match") == `"`+huella+`"` {
		w.WriteHeader(http.StatusNotModified)
		return
	}
	s.escribirImagen(w, r, tipo, marca.EstadoPublicada)
}

func (s *Servidor) imagenBorrador(w http.ResponseWriter, r *http.Request) {
	s.escribirImagen(w, r, r.PathValue("tipo"), marca.EstadoBorrador)
}

func (s *Servidor) escribirImagen(w http.ResponseWriter, r *http.Request, tipo, estado string) {
	if !marca.TipoImagenValido(tipo) {
		s.noEncontrado(w, r)
		return
	}
	contenido, _, err := s.marcas.Imagen(r.Context(), tenantID(r), tipo, estado)
	if errors.Is(err, marca.ErrNoEncontrada) {
		s.noEncontrado(w, r)
		return
	}
	if err != nil {
		s.errorInterno(w, r, err)
		return
	}
	w.Header().Set("Content-Type", "image/png")
	// PNG re-codificado por la aplicación y verificado por el SP; se sirve como image/png con nosniff.
	_, _ = w.Write(contenido) // #nosec G705
}
