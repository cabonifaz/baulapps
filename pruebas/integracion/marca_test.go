package integracion

import (
	"bytes"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/cabonifaz/baulapps/internal/marca"
	"github.com/cabonifaz/baulapps/internal/middleware"
	"github.com/cabonifaz/baulapps/internal/tenants"
)

func TestSPMarcaBorradorPublicarYDescartar(t *testing.T) {
	idAcme := crearTenant(t, "it-marca-acme", "Acme", tenants.EstadoActivo)
	idGlobex := crearTenant(t, "it-marca-globex", "Globex", tenants.EstadoActivo)
	repositorio := marca.NuevoRepositorio(bdApp)
	ctx, cancelar := contexto()
	defer cancelar()

	nueva := marca.Marca{Primario: "#0B3D2E", Secundario: "#4A2C2A", Acento: "#8A1C1C", TextoLogin: "Bienvenido a Acme"}
	if err := repositorio.GuardarBorrador(ctx, idAcme, actorDePrueba, nueva); err != nil {
		t.Fatal(err)
	}
	borrador, _ := repositorio.Obtener(ctx, idAcme, marca.EstadoBorrador)
	publicada, _ := repositorio.Obtener(ctx, idAcme, marca.EstadoPublicada)
	if borrador.Primario != "#0B3D2E" || borrador.TextoLogin != "Bienvenido a Acme" {
		t.Fatalf("borrador: %+v", borrador)
	}
	if publicada.Primario != marca.PrimarioPorDefecto || publicada.Version != 1 || borrador.IgualA(publicada) {
		t.Fatalf("guardar el borrador no debe cambiar lo publicado: %+v", publicada)
	}

	if err := repositorio.Publicar(ctx, idAcme, actorDePrueba); err != nil {
		t.Fatal(err)
	}
	publicada, _ = repositorio.Obtener(ctx, idAcme, marca.EstadoPublicada)
	if publicada.Primario != "#0B3D2E" || publicada.Version != 2 || !borrador.IgualA(publicada) {
		t.Fatalf("publicada tras publicar: %+v", publicada)
	}

	otra := nueva
	otra.Primario = "#222222"
	if err := repositorio.GuardarBorrador(ctx, idAcme, actorDePrueba, otra); err != nil {
		t.Fatal(err)
	}
	if err := repositorio.DescartarBorrador(ctx, idAcme, actorDePrueba); err != nil {
		t.Fatal(err)
	}
	borrador, _ = repositorio.Obtener(ctx, idAcme, marca.EstadoBorrador)
	if borrador.Primario != "#0B3D2E" {
		t.Fatalf("descartar debe volver a lo publicado: %+v", borrador)
	}

	globex, _ := repositorio.Obtener(ctx, idGlobex, marca.EstadoPublicada)
	if globex.Primario != marca.PrimarioPorDefecto || globex.Version != 1 || globex.TextoLogin != "" {
		t.Fatalf("la marca de un tenant alteró a otro: %+v", globex)
	}
}

func TestMarcaRechazaColoresInvalidosOSinContraste(t *testing.T) {
	id := crearTenant(t, "it-marca-color", "Colores", tenants.EstadoActivo)
	repositorio := marca.NuevoRepositorio(bdApp)
	ctx, cancelar := contexto()
	defer cancelar()

	casos := []struct {
		nombre string
		marca  marca.Marca
		codigo string
	}{
		{"primario amarillo claro", marca.Marca{Primario: "#FFEB3B", Secundario: "#5B4636", Acento: "#B45309"}, "MARCA_CONTRASTE_PRIMARIO"},
		{"secundario casi blanco", marca.Marca{Primario: "#1F3A5F", Secundario: "#F5F5F5", Acento: "#B45309"}, "MARCA_CONTRASTE_SECUNDARIO"},
		{"acento casi blanco", marca.Marca{Primario: "#1F3A5F", Secundario: "#5B4636", Acento: "#FFFDE7"}, "MARCA_CONTRASTE_ACENTO"},
		{"nombre de color", marca.Marca{Primario: "red", Secundario: "#5B4636", Acento: "#B45309"}, "MARCA_COLOR_INVALIDO"},
		{"inyección en el color", marca.Marca{Primario: "#000;}x{", Secundario: "#5B4636", Acento: "#B45309"}, "MARCA_COLOR_INVALIDO"},
		{"texto demasiado largo", marca.Marca{Primario: "#1F3A5F", Secundario: "#5B4636", Acento: "#B45309",
			TextoLogin: strings.Repeat("a", 501)}, "MARCA_TEXTO_LOGIN_INVALIDO"},
	}
	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			exigirCodigo(t, repositorio.GuardarBorrador(ctx, id, actorDePrueba, caso.marca), caso.codigo)
		})
	}
	// El SP valida el formato aunque alguien lo llame sin pasar por la aplicación.
	_, err := bdApp.ExecContext(ctx, "CALL sp_tenant_marca_guardar_borrador(?, NULL, '', '', ?, ?, ?, '')",
		id, "rojo", "#5B4636", "#B45309")
	if err == nil || !strings.Contains(err.Error(), "MARCA_COLOR_INVALIDO") {
		t.Fatalf("el SP debe rechazar colores con formato inválido: %v", err)
	}
}

func TestSPImagenesDeMarca(t *testing.T) {
	idAcme := crearTenant(t, "it-img-acme", "Acme", tenants.EstadoActivo)
	idGlobex := crearTenant(t, "it-img-globex", "Globex", tenants.EstadoActivo)
	repositorio := marca.NuevoRepositorio(bdApp)
	ctx, cancelar := contexto()
	defer cancelar()

	logo, err := marca.ProcesarImagen(marca.TipoLogo, imagenPNG(t, 120, 40))
	if err != nil {
		t.Fatal(err)
	}
	if err := repositorio.GuardarImagen(ctx, idAcme, actorDePrueba, logo); err != nil {
		t.Fatal(err)
	}
	if _, _, err := repositorio.Imagen(ctx, idAcme, marca.TipoLogo, marca.EstadoPublicada); !errors.Is(err, marca.ErrNoEncontrada) {
		t.Fatalf("la imagen no debe estar publicada todavía: %v", err)
	}
	if err := repositorio.Publicar(ctx, idAcme, actorDePrueba); err != nil {
		t.Fatal(err)
	}
	contenido, huella, err := repositorio.Imagen(ctx, idAcme, marca.TipoLogo, marca.EstadoPublicada)
	if err != nil || huella != logo.SHA256 || !bytes.Equal(contenido, logo.Contenido) {
		t.Fatalf("imagen publicada: huella %s, %v", huella, err)
	}
	publicada, _ := repositorio.Obtener(ctx, idAcme, marca.EstadoPublicada)
	if publicada.Logo != logo.SHA256 || publicada.Icono != "" {
		t.Fatalf("huellas de la marca: %+v", publicada)
	}
	if _, _, err := repositorio.Imagen(ctx, idGlobex, marca.TipoLogo, marca.EstadoPublicada); !errors.Is(err, marca.ErrNoEncontrada) {
		t.Fatalf("otro tenant no debe ver la imagen: %v", err)
	}

	// Quitar del borrador y publicar la elimina también de lo publicado.
	if err := repositorio.QuitarImagen(ctx, idAcme, actorDePrueba, marca.TipoLogo); err != nil {
		t.Fatal(err)
	}
	if err := repositorio.Publicar(ctx, idAcme, actorDePrueba); err != nil {
		t.Fatal(err)
	}
	if _, _, err := repositorio.Imagen(ctx, idAcme, marca.TipoLogo, marca.EstadoPublicada); !errors.Is(err, marca.ErrNoEncontrada) {
		t.Fatalf("la imagen quitada sigue publicada: %v", err)
	}
}

func TestSPImagenRechazaContenidoNoValidado(t *testing.T) {
	id := crearTenant(t, "it-img-malo", "Malo", tenants.EstadoActivo)
	repositorio := marca.NuevoRepositorio(bdApp)
	ctx, cancelar := contexto()
	defer cancelar()

	valida, err := marca.ProcesarImagen(marca.TipoIcono, imagenPNG(t, 32, 32))
	if err != nil {
		t.Fatal(err)
	}
	casos := []struct {
		nombre  string
		alterar func(*marca.Imagen)
		codigo  string
	}{
		{"svg directo al SP", func(i *marca.Imagen) { i.Contenido = []byte("<svg xmlns='http://www.w3.org/2000/svg'/>") }, "IMAGEN_FORMATO_INVALIDO"},
		{"huella que no corresponde", func(i *marca.Imagen) { i.SHA256 = strings.Repeat("0", 64) }, "IMAGEN_HUELLA_INVALIDA"},
		{"tipo desconocido", func(i *marca.Imagen) { i.Tipo = "fondo" }, "IMAGEN_TIPO_INVALIDO"},
		{"medidas enormes", func(i *marca.Imagen) { i.Ancho, i.Alto = 5000, 5000 }, "IMAGEN_DIMENSIONES_INVALIDAS"},
		{"ícono no cuadrado", func(i *marca.Imagen) { i.Ancho = 64 }, "IMAGEN_DEBE_SER_CUADRADA"},
		{"vacía", func(i *marca.Imagen) { i.Contenido = nil }, "IMAGEN_PESO_INVALIDO"},
	}
	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			alterada := valida
			caso.alterar(&alterada)
			exigirCodigo(t, repositorio.GuardarImagen(ctx, id, actorDePrueba, alterada), caso.codigo)
		})
	}
}

func TestFlujoDeMarcaPorHTTP(t *testing.T) {
	idAcme := crearTenant(t, "it-web-acme", "Acme Web", tenants.EstadoActivo)
	crearTenant(t, "it-web-globex", "Globex Web", tenants.EstadoActivo)
	handler := handlerDePrueba(t, "", io.Discard)
	admin := persona{rol: middleware.RolAdminTenant, tenantID: idAcme}
	base := "/t/it-web-acme"

	temaInicial := ver(handler, base+"/tema.css", anonimo)
	exigirEstado(t, temaInicial, http.StatusOK)
	exigirTexto(t, temaInicial, "--color-primario:#1F3A5F")
	etagInicial := temaInicial.Header().Get("ETag")
	if etagInicial == "" || temaInicial.Header().Get("Cache-Control") != "no-cache" {
		t.Fatalf("cabeceras del tema: %v", temaInicial.Header())
	}
	revalidacion := httptestGet(base+"/tema.css", "If-None-Match", etagInicial)
	exigirEstado(t, enviar(handler, revalidacion, anonimo), http.StatusNotModified)

	// Guardar el borrador no cambia lo que ven los demás.
	colores := url.Values{"color_primario": {"#0b3d2e"}, "color_secundario": {"#4A2C2A"},
		"color_acento": {"#8A1C1C"}, "texto_login": {"Hola <b>equipo</b>"}}
	exigirEstado(t, publicar(handler, base+"/configuracion/marca", admin, colores), http.StatusSeeOther)
	exigirTexto(t, ver(handler, base+"/tema.css", anonimo), "--color-primario:#1F3A5F")
	exigirTexto(t, ver(handler, base+"/configuracion/marca/borrador/tema.css", admin), "--color-primario:#0B3D2E")

	vistaPrevia := ver(handler, base+"/configuracion/marca/vista-previa", admin)
	exigirEstado(t, vistaPrevia, http.StatusOK)
	exigirTexto(t, vistaPrevia, base+"/configuracion/marca/borrador/tema.css")
	exigirTexto(t, vistaPrevia, "Hola &lt;b&gt;equipo&lt;/b&gt;")

	pantalla := ver(handler, base+"/configuracion/marca", admin)
	exigirTexto(t, pantalla, "Hay cambios en el borrador")

	// Subir el logo y publicar.
	exigirEstado(t, subir(t, handler, base+"/configuracion/marca/imagenes/logo", admin, "logo.png", imagenPNG(t, 200, 60)), http.StatusSeeOther)
	exigirEstado(t, ver(handler, base+"/marca/logo", anonimo), http.StatusNotFound)
	exigirEstado(t, ver(handler, base+"/configuracion/marca/borrador/logo", admin), http.StatusOK)
	exigirEstado(t, publicar(handler, base+"/configuracion/marca/publicar", admin, nil), http.StatusSeeOther)

	temaNuevo := ver(handler, base+"/tema.css", anonimo)
	exigirTexto(t, temaNuevo, "--color-primario:#0B3D2E")
	if temaNuevo.Header().Get("ETag") == etagInicial {
		t.Fatal("el ETag del tema debe cambiar al publicar")
	}
	logo := ver(handler, base+"/marca/logo", anonimo)
	exigirEstado(t, logo, http.StatusOK)
	if logo.Header().Get("Content-Type") != "image/png" || !bytes.HasPrefix(logo.Body.Bytes(), []byte("\x89PNG")) {
		t.Fatalf("el logo debe servirse como PNG: %s", logo.Header().Get("Content-Type"))
	}
	revalidarLogo := httptestGet(base+"/marca/logo", "If-None-Match", logo.Header().Get("ETag"))
	exigirEstado(t, enviar(handler, revalidarLogo, anonimo), http.StatusNotModified)
	exigirTexto(t, ver(handler, base+"/ingresar", anonimo), base+"/marca/logo?v=")

	// Aislamiento: el otro tenant conserva su tema y no tiene logo.
	exigirTexto(t, ver(handler, "/t/it-web-globex/tema.css", anonimo), "--color-primario:#1F3A5F")
	exigirEstado(t, ver(handler, "/t/it-web-globex/marca/logo", anonimo), http.StatusNotFound)
}

func TestSubidaDeImagenesRechazaArchivosPeligrosos(t *testing.T) {
	id := crearTenant(t, "it-subida", "Subidas", tenants.EstadoActivo)
	handler := handlerDePrueba(t, "", io.Discard)
	admin := persona{rol: middleware.RolAdminTenant, tenantID: id}
	base := "/t/it-subida/configuracion/marca/imagenes/"

	casos := []struct {
		nombre, tipo, archivo string
		contenido             []byte
		estado                int
		mensaje               string
	}{
		{"svg con script", "logo", "logo.svg", []byte(`<svg xmlns="http://www.w3.org/2000/svg"><script>alert(1)</script></svg>`), 422, "PNG, JPG o WebP"},
		{"svg disfrazado de png", "logo", "logo.png", []byte(`<?xml version="1.0"?><svg/>`), 422, "PNG, JPG o WebP"},
		{"html", "logo", "logo.png", []byte("<html><script>alert(1)</script></html>"), 422, "PNG, JPG o WebP"},
		{"gif", "logo", "logo.gif", []byte("GIF89a\x01\x00\x01\x00\x00\x00\x00;"), 422, "PNG, JPG o WebP"},
		{"png truncado", "logo", "logo.png", []byte("\x89PNG\r\n\x1a\nbasura"), 422, "PNG, JPG o WebP"},
		{"favicon rectangular", "favicon", "f.png", imagenPNG(t, 64, 32), 422, "deben ser cuadrados"},
		{"demasiado ancha", "logo", "l.png", imagenPNG(t, 1100, 10), 422, "1024"},
		{"tipo inexistente", "fondo", "l.png", imagenPNG(t, 10, 10), 422, "tipo de imagen"},
		{"más de 512 KB", "logo", "l.png", append(imagenPNG(t, 10, 10), make([]byte, 600<<10)...), 422, "512 KB"},
		{"formulario de más de 1 MiB", "logo", "l.png", make([]byte, 2<<20), 413, "tamaño permitido"},
	}
	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			w := subir(t, handler, base+caso.tipo, admin, caso.archivo, caso.contenido)
			exigirEstado(t, w, caso.estado)
			exigirTexto(t, w, caso.mensaje)
		})
	}
	ctx, cancelar := contexto()
	defer cancelar()
	borrador, err := marca.NuevoRepositorio(bdApp).Obtener(ctx, id, marca.EstadoBorrador)
	if err != nil || borrador.Logo != "" || borrador.Favicon != "" {
		t.Fatalf("ningún archivo rechazado debe quedar guardado: %+v, %v", borrador, err)
	}
}

func httptestGet(ruta, cabecera, valor string) *http.Request {
	r, _ := http.NewRequest(http.MethodGet, ruta, nil)
	r.RemoteAddr = "192.0.2.1:1234"
	r.Header.Set(cabecera, valor)
	return r
}
