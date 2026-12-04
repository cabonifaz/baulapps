package integracion

import (
	"bytes"
	"context"
	"image"
	"image/color"
	"image/png"
	"io"
	"log/slog"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"testing"

	"github.com/cabonifaz/baulapps/internal/acceso"
	"github.com/cabonifaz/baulapps/internal/auditoria"
	"github.com/cabonifaz/baulapps/internal/bd"
	"github.com/cabonifaz/baulapps/internal/config"
	"github.com/cabonifaz/baulapps/internal/middleware"
	"github.com/cabonifaz/baulapps/internal/servidor"
	"github.com/cabonifaz/baulapps/internal/tenants"
	"github.com/cabonifaz/baulapps/internal/usuarios"
)

const (
	hostDePrueba   = "baul.test"
	emisorDePrueba = "http://baul.test"
)

var actorDePrueba = auditoria.Actor{IP: "192.0.2.10", Solicitud: "prueba"}

// tablasPorTenant son las tablas con datos de un tenant, en orden de borrado.
var tablasPorTenant = []string{
	"auditoria", "eventos_seguridad", "sesiones", "codigos_acceso", "usuario_mfa", "usuario_campos", "usuarios",
	"campos_personalizados", "tenant_imagenes", "tenant_marca", "tenant_apps",
	"tenant_preferencias", "tenant_seguridad",
}

// crearTenant da de alta un tenant con el SP real y lo elimina al terminar el test.
func crearTenant(t *testing.T, codigo, nombre, estado string) int64 {
	t.Helper()
	borrarTenant(t, codigo)
	t.Cleanup(func() { borrarTenant(t, codigo) })

	ctx, cancelar := contexto()
	defer cancelar()
	repositorio := tenants.NuevoRepositorio(bdApp)
	id, err := repositorio.Crear(ctx, tenants.IDPlataforma, actorDePrueba, tenants.Identidad{Codigo: codigo, Nombre: nombre})
	if err != nil {
		t.Fatalf("crear tenant %s: %v", codigo, err)
	}
	if estado == tenants.EstadoSuspendido {
		if err := repositorio.CambiarEstado(ctx, tenants.IDPlataforma, actorDePrueba, id, estado); err != nil {
			t.Fatalf("suspender tenant %s: %v", codigo, err)
		}
	}
	return id
}

func borrarTenant(t *testing.T, codigo string) {
	t.Helper()
	ctx, cancelar := contexto()
	defer cancelar()
	for _, tabla := range tablasPorTenant {
		sentencia := "DELETE FROM " + tabla + " WHERE tenant_id IN (SELECT id FROM tenants WHERE codigo = ?)"
		if _, err := bdMigracion.ExecContext(ctx, sentencia, codigo); err != nil {
			t.Fatalf("limpiar %s de %s: %v", tabla, codigo, err)
		}
	}
	if _, err := bdMigracion.ExecContext(ctx, "DELETE FROM tenants WHERE codigo = ?", codigo); err != nil {
		t.Fatalf("limpiar tenant %s: %v", codigo, err)
	}
}

// exigirCodigo falla si el error no es el rechazo de negocio esperado.
func exigirCodigo(t *testing.T, err error, esperado string) {
	t.Helper()
	codigo, esNegocio := bd.CodigoNegocio(err)
	if !esNegocio || codigo != esperado {
		t.Fatalf("se esperaba el rechazo %s, se obtuvo: %v", esperado, err)
	}
}

// persona representa al usuario que hace una solicitud de prueba. El autenticador de
// prueba lo convierte en la identidad de la solicitud, como hará el middleware de sesión.
type persona struct {
	rol      string
	tenantID int64
}

var anonimo = persona{}

func autenticadorDePrueba(siguiente http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rol := r.Header.Get("X-Prueba-Rol")
		if rol == "" {
			siguiente.ServeHTTP(w, r)
			return
		}
		tenantID, _ := strconv.ParseInt(r.Header.Get("X-Prueba-Tenant"), 10, 64)
		ctx := middleware.ConIdentidad(r.Context(), middleware.Identidad{
			UsuarioID: 99, TenantID: tenantID, Nombre: "Persona de Prueba", Rol: rol,
		})
		siguiente.ServeHTTP(w, r.WithContext(ctx))
	})
}

func handlerDePrueba(t *testing.T, dominioBase string, registro io.Writer) http.Handler {
	t.Helper()
	logger := slog.New(slog.NewJSONHandler(registro, nil))
	srv, err := servidor.Nuevo(configDePrueba(dominioBase), bdApp, logger, servidor.ConAutenticador(autenticadorDePrueba))
	if err != nil {
		t.Fatal(err)
	}
	handler, err := srv.Handler()
	if err != nil {
		t.Fatal(err)
	}
	return handler
}

func enviar(handler http.Handler, r *http.Request, quien persona) *httptest.ResponseRecorder {
	r.Host = hostDePrueba
	if quien.rol != "" {
		r.Header.Set("X-Prueba-Rol", quien.rol)
		r.Header.Set("X-Prueba-Tenant", strconv.FormatInt(quien.tenantID, 10))
	}
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, r)
	return w
}

func ver(handler http.Handler, ruta string, quien persona) *httptest.ResponseRecorder {
	return enviar(handler, httptest.NewRequest(http.MethodGet, ruta, nil), quien)
}

func publicar(handler http.Handler, ruta string, quien persona, formulario url.Values) *httptest.ResponseRecorder {
	r := httptest.NewRequest(http.MethodPost, ruta, strings.NewReader(formulario.Encode()))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	return enviar(handler, r, quien)
}

func subir(t *testing.T, handler http.Handler, ruta string, quien persona, nombre string, contenido []byte) *httptest.ResponseRecorder {
	t.Helper()
	var cuerpo bytes.Buffer
	escritor := multipart.NewWriter(&cuerpo)
	parte, err := escritor.CreateFormFile("archivo", nombre)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := parte.Write(contenido); err != nil {
		t.Fatal(err)
	}
	if err := escritor.Close(); err != nil {
		t.Fatal(err)
	}
	r := httptest.NewRequest(http.MethodPost, ruta, &cuerpo)
	r.Header.Set("Content-Type", escritor.FormDataContentType())
	return enviar(handler, r, quien)
}

// imagenPNG genera un PNG de un solo color con las medidas indicadas.
func imagenPNG(t *testing.T, ancho, alto int) []byte {
	t.Helper()
	lienzo := image.NewRGBA(image.Rect(0, 0, ancho, alto))
	for y := range alto {
		for x := range ancho {
			lienzo.Set(x, y, color.RGBA{R: 31, G: 58, B: 95, A: 255})
		}
	}
	var salida bytes.Buffer
	if err := png.Encode(&salida, lienzo); err != nil {
		t.Fatal(err)
	}
	return salida.Bytes()
}

func exigirEstado(t *testing.T, w *httptest.ResponseRecorder, esperado int) {
	t.Helper()
	if w.Code != esperado {
		t.Fatalf("estado = %d, se esperaba %d. Cuerpo: %.300s", w.Code, esperado, w.Body.String())
	}
}

func exigirTexto(t *testing.T, w *httptest.ResponseRecorder, texto string) {
	t.Helper()
	if !strings.Contains(w.Body.String(), texto) {
		t.Fatalf("la respuesta no contiene %q. Cuerpo: %.600s", texto, w.Body.String())
	}
}

// llaveDePrueba es una llave maestra fija, solo para la base de pruebas.
const llaveDePrueba = "AAECAwQFBgcICQoLDA0ODxAREhMUFRYXGBkaGxwdHh8="

func configDePrueba(dominioBase string) config.Config {
	return config.Config{Entorno: "test", DominioBase: dominioBase, LimitePorSegundo: 1000, LimiteRafaga: 1000,
		LlaveMaestra: llaveDePrueba, LimiteAccesoPorMinuto: 6000, URLPublica: emisorDePrueba}
}

// handlerConSesiones arma el servidor con el middleware de sesión real (cookies).
func handlerConSesiones(t *testing.T, registro io.Writer) http.Handler {
	t.Helper()
	srv, err := servidor.Nuevo(configDePrueba(""), bdApp, slog.New(slog.NewJSONHandler(registro, nil)))
	if err != nil {
		t.Fatal(err)
	}
	handler, err := srv.Handler()
	if err != nil {
		t.Fatal(err)
	}
	return handler
}

// navegador conserva la cookie de sesión entre solicitudes, como un navegador real.
type navegador struct {
	t       *testing.T
	handler http.Handler
	cookie  *http.Cookie
}

func (n *navegador) pedir(metodo, ruta string, formulario url.Values) *httptest.ResponseRecorder {
	n.t.Helper()
	r := httptest.NewRequest(metodo, ruta, strings.NewReader(formulario.Encode()))
	r.Host = hostDePrueba
	if metodo == http.MethodPost {
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	if n.cookie != nil {
		r.AddCookie(n.cookie)
	}
	w := httptest.NewRecorder()
	n.handler.ServeHTTP(w, r)
	for _, c := range w.Result().Cookies() {
		if c.Name != "baul_sesion" {
			continue
		}
		if c.MaxAge < 0 {
			n.cookie = nil
		} else {
			n.cookie = c
		}
	}
	return w
}

func (n *navegador) ver(ruta string) *httptest.ResponseRecorder {
	return n.pedir(http.MethodGet, ruta, nil)
}

func (n *navegador) publicar(ruta string, formulario url.Values) *httptest.ResponseRecorder {
	return n.pedir(http.MethodPost, ruta, formulario)
}

// ingresar inicia sesión y falla el test si no redirige a destino.
func (n *navegador) ingresar(base, correo, clave, destino string) {
	n.t.Helper()
	w := n.publicar(base+"/ingresar", url.Values{"correo": {correo}, "clave": {clave}})
	exigirRedireccion(n.t, w, destino)
}

func exigirRedireccion(t *testing.T, w *httptest.ResponseRecorder, destino string) {
	t.Helper()
	if w.Code != http.StatusSeeOther || w.Header().Get("Location") != destino {
		t.Fatalf("se esperaba redirección a %s; estado %d, destino %q. Cuerpo: %.300s",
			destino, w.Code, w.Header().Get("Location"), w.Body.String())
	}
}

const claveDePrueba = "Clave-Segura-2026"

// crearUsuario da de alta un usuario con los SP reales. Si clave no es "", le define
// la contraseña canjeando un código de acceso, igual que lo haría la persona.
func crearUsuario(t *testing.T, tenantID int64, correo, rol, clave string) int64 {
	t.Helper()
	ctx, cancelar := contexto()
	defer cancelar()
	id, err := usuarios.NuevoRepositorio(bdApp).Crear(ctx, tenantID, actorDePrueba,
		usuarios.Usuario{Correo: correo, Nombre: "Persona " + correo, Rol: rol})
	if err != nil {
		t.Fatalf("crear usuario %s: %v", correo, err)
	}
	if clave != "" {
		definirClaveCon(ctx, t, tenantID, id, correo, clave)
	}
	return id
}

func definirClave(t *testing.T, tenantID, usuarioID int64, correo, clave string) {
	t.Helper()
	ctx, cancelar := contexto()
	defer cancelar()
	definirClaveCon(ctx, t, tenantID, usuarioID, correo, clave)
}

func definirClaveCon(ctx context.Context, t *testing.T, tenantID, usuarioID int64, correo, clave string) {
	t.Helper()
	repositorio := acceso.NuevoRepositorio(bdApp)
	codigo, codigoHash := acceso.NuevoCodigo()
	if err := repositorio.CrearCodigo(ctx, tenantID, actorDePrueba, usuarioID, codigoHash); err != nil {
		t.Fatalf("crear código de %s: %v", correo, err)
	}
	hash, err := acceso.HashClave(clave)
	if err != nil {
		t.Fatal(err)
	}
	if err := repositorio.ConsumirCodigo(ctx, tenantID, actorDePrueba, correo, acceso.HashCodigo(codigo), hash); err != nil {
		t.Fatalf("definir clave de %s: %v", correo, err)
	}
}
