package integracion

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"testing"

	"github.com/cabonifaz/baulapps/internal/middleware"
	"github.com/cabonifaz/baulapps/internal/tenants"
)

// rutasProtegidas son todas las rutas que exigen sesión. Si se agrega una ruta
// protegida al servidor, debe agregarse aquí.
var rutasProtegidas = []struct {
	metodo, ruta string
	soloSuper    bool
}{
	{http.MethodGet, "/plataforma/tenants", true},
	{http.MethodPost, "/plataforma/tenants", true},
	{http.MethodPost, "/plataforma/tenants/2/estado", true},
	{http.MethodGet, "/plataforma/tenants/2/administrador", true},
	{http.MethodPost, "/plataforma/tenants/2/administrador", true},
	{http.MethodGet, "/plataforma/apps", true},
	{http.MethodPost, "/plataforma/apps", true},
	{http.MethodGet, "/plataforma/apps/1", true},
	{http.MethodPost, "/plataforma/apps/1", true},
	{http.MethodPost, "/plataforma/apps/1/icono", true},
	{http.MethodPost, "/plataforma/apps/1/probar", true},
	{http.MethodPost, "/plataforma/apps/1/estado", true},
	{http.MethodPost, "/plataforma/apps/1/secreto", true},
	{http.MethodPost, "/plataforma/apps/1/secretos/1/revocar", true},
	{http.MethodPost, "/plataforma/apps/1/tenants", true},
	{http.MethodGet, "/usuarios", false},
	{http.MethodPost, "/usuarios", false},
	{http.MethodGet, "/usuarios/1", false},
	{http.MethodPost, "/usuarios/1", false},
	{http.MethodPost, "/usuarios/1/codigo", false},
	{http.MethodPost, "/usuarios/1/mfa/restablecer", false},
	{http.MethodGet, "/configuracion/eventos", false},
	{http.MethodGet, "/configuracion/identidad", false},
	{http.MethodPost, "/configuracion/identidad", false},
	{http.MethodGet, "/configuracion/preferencias", false},
	{http.MethodPost, "/configuracion/preferencias", false},
	{http.MethodGet, "/configuracion/seguridad", false},
	{http.MethodPost, "/configuracion/seguridad", false},
	{http.MethodGet, "/configuracion/campos", false},
	{http.MethodPost, "/configuracion/campos", false},
	{http.MethodPost, "/configuracion/campos/1", false},
	{http.MethodPost, "/configuracion/campos/1/eliminar", false},
	{http.MethodGet, "/configuracion/auditoria", false},
	{http.MethodGet, "/configuracion/baul", false},
	{http.MethodPost, "/configuracion/baul/preferencias", false},
	{http.MethodPost, "/configuracion/baul/apps/1", false},
	{http.MethodGet, "/configuracion/marca", false},
	{http.MethodPost, "/configuracion/marca", false},
	{http.MethodPost, "/configuracion/marca/publicar", false},
	{http.MethodPost, "/configuracion/marca/descartar", false},
	{http.MethodPost, "/configuracion/marca/imagenes/logo", false},
	{http.MethodPost, "/configuracion/marca/imagenes/logo/quitar", false},
	{http.MethodGet, "/configuracion/marca/vista-previa", false},
	{http.MethodGet, "/configuracion/marca/borrador/tema.css", false},
	{http.MethodGet, "/configuracion/marca/borrador/logo", false},
}

// rutasDeSesion bastan con haber ingresado, sin importar el rol. Las de MFA admiten la
// sesión que aún debe configurarlo, por eso no pasan por el control de rol.
var rutasDeSesion = []struct{ metodo, ruta string }{
	{http.MethodGet, "/"},
	{http.MethodGet, "/cuenta"},
	{http.MethodPost, "/cuenta/clave"},
	{http.MethodGet, "/apps/1/icono"},
	{http.MethodGet, "/cuenta/mfa"},
	{http.MethodPost, "/cuenta/mfa/iniciar"},
	{http.MethodGet, "/cuenta/mfa/qr"},
	{http.MethodPost, "/cuenta/mfa/confirmar"},
}

// estadoSinSesion: sin sesión, una página lleva a Ingresar y una acción se rechaza.
func estadoSinSesion(metodo string) int {
	if metodo == http.MethodGet {
		return http.StatusSeeOther
	}
	return http.StatusUnauthorized
}

func pedirProtegida(handler http.Handler, metodo, ruta string, quien persona) *httptest.ResponseRecorder {
	if metodo == http.MethodPost {
		return publicar(handler, ruta, quien, url.Values{})
	}
	return ver(handler, ruta, quien)
}

func TestRutasProtegidasExigenSesionYRol(t *testing.T) {
	idAcme := crearTenant(t, "it-acc-acme", "Acme", tenants.EstadoActivo)
	idGlobex := crearTenant(t, "it-acc-globex", "Globex", tenants.EstadoActivo)
	var registro bytes.Buffer
	handler := handlerDePrueba(t, "", &registro)

	intrusos := []struct {
		nombre string
		quien  persona
		estado int
	}{
		{"sin sesión", anonimo, http.StatusUnauthorized},
		{"usuario común del tenant", persona{middleware.RolUsuario, idAcme}, http.StatusForbidden},
		{"administrador de otro tenant", persona{middleware.RolAdminTenant, idGlobex}, http.StatusForbidden},
		{"super administrador fuera de su tenant", persona{middleware.RolSuperAdmin, tenants.IDPlataforma}, http.StatusForbidden},
		{"rol de super administrador en un tenant común", persona{middleware.RolSuperAdmin, idAcme}, http.StatusForbidden},
		{"rol inventado", persona{"dueño", idAcme}, http.StatusForbidden},
	}
	for _, intruso := range intrusos {
		t.Run(intruso.nombre, func(t *testing.T) {
			for _, ruta := range rutasProtegidas {
				w := pedirProtegida(handler, ruta.metodo, "/t/it-acc-acme"+ruta.ruta, intruso.quien)
				esperado := intruso.estado
				if intruso.quien == anonimo {
					esperado = estadoSinSesion(ruta.metodo)
				}
				if w.Code != esperado {
					t.Errorf("%s %s: estado %d, se esperaba %d", ruta.metodo, ruta.ruta, w.Code, esperado)
				}
				if destino := w.Header().Get("Location"); w.Code == http.StatusSeeOther && destino != "/t/it-acc-acme/ingresar" {
					t.Errorf("%s %s: redirige a %q", ruta.metodo, ruta.ruta, destino)
				}
			}
		})
	}

	t.Run("administrador del tenant no entra a plataforma", func(t *testing.T) {
		admin := persona{middleware.RolAdminTenant, idAcme}
		adminPlataforma := persona{middleware.RolAdminTenant, tenants.IDPlataforma}
		for _, ruta := range rutasProtegidas {
			if !ruta.soloSuper {
				continue
			}
			if w := pedirProtegida(handler, ruta.metodo, "/t/it-acc-acme"+ruta.ruta, admin); w.Code != http.StatusForbidden {
				t.Errorf("%s %s como admin de tenant: estado %d", ruta.metodo, ruta.ruta, w.Code)
			}
			if w := pedirProtegida(handler, ruta.metodo, "/t/plataforma"+ruta.ruta, adminPlataforma); w.Code != http.StatusForbidden {
				t.Errorf("%s %s como admin del tenant plataforma: estado %d", ruta.metodo, ruta.ruta, w.Code)
			}
		}
	})

	t.Run("rutas de sesión sin haber ingresado", func(t *testing.T) {
		for _, ruta := range rutasDeSesion {
			w := pedirProtegida(handler, ruta.metodo, "/t/it-acc-acme"+ruta.ruta, anonimo)
			if w.Code != estadoSinSesion(ruta.metodo) {
				t.Errorf("%s %s: estado %d", ruta.metodo, ruta.ruta, w.Code)
			}
		}
	})

	if !strings.Contains(registro.String(), `"evento":"acceso_denegado"`) {
		t.Error("los 403 deben quedar registrados como evento de seguridad")
	}
	ctx, cancelar := contexto()
	defer cancelar()
	identidad, err := tenants.NuevoRepositorio(bdApp).Identidad(ctx, idAcme)
	if err != nil || identidad.Nombre != "Acme" {
		t.Fatalf("ningún intento rechazado debe modificar datos: %+v, %v", identidad, err)
	}
}

func TestAdministradorConfiguraSuTenant(t *testing.T) {
	idAcme := crearTenant(t, "it-cfg-acme", "Acme", tenants.EstadoActivo)
	idGlobex := crearTenant(t, "it-cfg-globex", "Globex", tenants.EstadoActivo)
	handler := handlerDePrueba(t, "", io.Discard)
	admin := persona{middleware.RolAdminTenant, idAcme}
	base := "/t/it-cfg-acme/configuracion"

	for ruta, titulo := range map[string]string{
		"/identidad": "<h1>Identidad</h1>", "/marca": "<h1>Marca</h1>", "/preferencias": "<h1>Preferencias</h1>",
		"/seguridad": "<h1>Seguridad</h1>", "/campos": "<h1>Campos personalizados</h1>", "/auditoria": "<h1>Auditoría</h1>",
	} {
		w := ver(handler, base+ruta, admin)
		exigirEstado(t, w, http.StatusOK)
		exigirTexto(t, w, titulo)
		exigirTexto(t, w, "Persona de Prueba")
	}

	// Identidad: el formulario intenta colar otro tenant y otro código; ambos se ignoran.
	identidad := url.Values{"nombre": {"Acme Renovada"}, "razon_social": {"Acme S.A.C."}, "ruc": {"20111111111"},
		"tenant_id": {strconv.FormatInt(idGlobex, 10)}, "codigo": {"it-cfg-globex"}, "id": {strconv.FormatInt(idGlobex, 10)}}
	guardado := publicar(handler, base+"/identidad?tenant_id="+strconv.FormatInt(idGlobex, 10), admin, identidad)
	exigirEstado(t, guardado, http.StatusSeeOther)
	if destino := guardado.Header().Get("Location"); destino != base+"/identidad?aviso=guardado" {
		t.Fatalf("redirección inesperada: %s", destino)
	}
	exigirTexto(t, ver(handler, base+"/identidad?aviso=guardado", admin), "Los cambios se guardaron.")
	exigirTexto(t, ver(handler, "/t/it-cfg-acme/ingresar", anonimo), "Acme Renovada")
	exigirTexto(t, ver(handler, "/t/it-cfg-globex/ingresar", anonimo), "Baúl de Globex")

	rechazo := publicar(handler, base+"/identidad", admin, url.Values{"nombre": {"Acme"}, "ruc": {"123"}})
	exigirEstado(t, rechazo, http.StatusUnprocessableEntity)
	exigirTexto(t, rechazo, "El RUC debe tener 11 dígitos.")

	exigirEstado(t, publicar(handler, base+"/preferencias", admin,
		url.Values{"zona_horaria": {"America/Bogota"}, "idioma": {"es"}}), http.StatusSeeOther)
	zonaMala := publicar(handler, base+"/preferencias", admin, url.Values{"zona_horaria": {"Luna/Mar"}, "idioma": {"es"}})
	exigirEstado(t, zonaMala, http.StatusUnprocessableEntity)
	exigirTexto(t, zonaMala, "La zona horaria no existe")

	seguridad := url.Values{"mfa_obligatorio": {"1"}, "sesion_minutos": {"60"}, "clave_longitud_minima": {"14"},
		"clave_requiere_numero": {"1"}, "max_intentos": {"4"}, "bloqueo_minutos": {"30"}}
	exigirEstado(t, publicar(handler, base+"/seguridad", admin, seguridad), http.StatusSeeOther)
	seguridad.Set("sesion_minutos", "abc")
	exigirTexto(t, publicar(handler, base+"/seguridad", admin, seguridad), "La duración de la sesión")

	campo := url.Values{"clave": {"area"}, "etiqueta": {"Área"}, "tipo": {"lista"}, "opciones": {"Ventas\r\nSoporte\r\n\r\n"}, "orden": {"1"}}
	exigirEstado(t, publicar(handler, base+"/campos", admin, campo), http.StatusSeeOther)
	exigirTexto(t, publicar(handler, base+"/campos", admin, campo), "Ya existe un campo con esa clave.")
	exigirTexto(t, ver(handler, base+"/campos", admin), "Ventas\nSoporte")

	ctx, cancelar := contexto()
	defer cancelar()
	repositorio := tenants.NuevoRepositorio(bdApp)
	seguridadGuardada, _ := repositorio.Seguridad(ctx, idAcme)
	if !seguridadGuardada.MFAObligatorio || seguridadGuardada.SesionMinutos != 60 || seguridadGuardada.ClaveRequiereMayuscula {
		t.Fatalf("seguridad guardada: %+v", seguridadGuardada)
	}
	globex, _ := repositorio.Identidad(ctx, idGlobex)
	if globex.Nombre != "Globex" || globex.RUC != "" {
		t.Fatalf("los datos enviados en el formulario alteraron otro tenant: %+v", globex)
	}

	// Un administrador no puede tocar campos de otro tenant aunque conozca su identificador.
	campos, _ := repositorio.Campos(ctx, idAcme)
	rutaCampoAjeno := "/t/it-cfg-globex/configuracion/campos/" + strconv.FormatInt(campos[0].ID, 10)
	adminGlobex := persona{middleware.RolAdminTenant, idGlobex}
	ajeno := publicar(handler, rutaCampoAjeno, adminGlobex, url.Values{"etiqueta": {"Robado"}, "opciones": {"x"}, "orden": {"1"}})
	exigirEstado(t, ajeno, http.StatusUnprocessableEntity)
	exigirTexto(t, ajeno, "El campo no existe.")
	exigirTexto(t, publicar(handler, rutaCampoAjeno+"/eliminar", adminGlobex, nil), "El campo no existe.")

	bitacora := ver(handler, base+"/auditoria", admin)
	exigirTexto(t, bitacora, "tenant.identidad.actualizar")
	exigirTexto(t, bitacora, "campo.crear")
	bitacoraGlobex := ver(handler, "/t/it-cfg-globex/configuracion/auditoria", adminGlobex)
	if strings.Contains(bitacoraGlobex.Body.String(), "campo.crear") {
		t.Fatal("la bitácora de un tenant muestra cambios de otro")
	}
}

func TestSuperAdministradorGestionaTenants(t *testing.T) {
	borrarTenant(t, "it-por-web")
	t.Cleanup(func() { borrarTenant(t, "it-por-web") })
	handler := handlerDePrueba(t, "", io.Discard)
	super := persona{middleware.RolSuperAdmin, tenants.IDPlataforma}
	base := "/t/plataforma/plataforma/tenants"

	alta := url.Values{"codigo": {"it-por-web"}, "nombre": {"Creado por Web"}, "ruc": {"20222222222"}}
	exigirEstado(t, publicar(handler, base, super, alta), http.StatusSeeOther)
	duplicado := publicar(handler, base, super, alta)
	exigirEstado(t, duplicado, http.StatusUnprocessableEntity)
	exigirTexto(t, duplicado, "Ya existe un tenant con ese código.")

	listado := ver(handler, base+"?buscar=Creado+por+Web", super)
	exigirEstado(t, listado, http.StatusOK)
	exigirTexto(t, listado, "it-por-web")
	exigirTexto(t, listado, "Suspender")
	exigirTexto(t, ver(handler, "/t/it-por-web/ingresar", anonimo), "Baúl de Creado por Web")

	ctx, cancelar := contexto()
	defer cancelar()
	nuevo, err := tenants.NuevoRepositorio(bdApp).BuscarPorCodigo(ctx, "it-por-web")
	if err != nil {
		t.Fatal(err)
	}
	rutaEstado := base + "/" + strconv.FormatInt(nuevo.ID, 10) + "/estado"
	exigirEstado(t, publicar(handler, rutaEstado, super, url.Values{"estado": {tenants.EstadoSuspendido}}), http.StatusSeeOther)
	exigirEstado(t, ver(handler, "/t/it-por-web/ingresar", anonimo), http.StatusForbidden)
	exigirEstado(t, publicar(handler, rutaEstado, super, url.Values{"estado": {tenants.EstadoActivo}}), http.StatusSeeOther)
	exigirEstado(t, ver(handler, "/t/it-por-web/ingresar", anonimo), http.StatusOK)

	protegido := publicar(handler, base+"/1/estado", super, url.Values{"estado": {tenants.EstadoSuspendido}})
	exigirEstado(t, protegido, http.StatusUnprocessableEntity)
	exigirTexto(t, protegido, "no se puede suspender")
}

func TestFormulariosDeOtroOrigenSonRechazados(t *testing.T) {
	id := crearTenant(t, "it-csrf", "CSRF SA", tenants.EstadoActivo)
	var registro bytes.Buffer
	handler := handlerDePrueba(t, "", &registro)
	admin := persona{middleware.RolAdminTenant, id}

	for nombre, cabeceras := range map[string][2]string{
		"sec-fetch-site cross-site": {"Sec-Fetch-Site", "cross-site"},
		"origin ajeno":              {"Origin", "https://sitio-malicioso.example"},
	} {
		t.Run(nombre, func(t *testing.T) {
			r := httptest.NewRequest(http.MethodPost, "/t/it-csrf/configuracion/identidad",
				strings.NewReader(url.Values{"nombre": {"Tomado"}}.Encode()))
			r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			r.Header.Set(cabeceras[0], cabeceras[1])
			exigirEstado(t, enviar(handler, r, admin), http.StatusForbidden)
		})
	}
	ctx, cancelar := contexto()
	defer cancelar()
	identidad, _ := tenants.NuevoRepositorio(bdApp).Identidad(ctx, id)
	if identidad.Nombre != "CSRF SA" {
		t.Fatalf("un formulario de otro origen modificó datos: %+v", identidad)
	}
	if !strings.Contains(registro.String(), `"evento":"csrf_rechazado"`) {
		t.Error("el rechazo por origen debe quedar registrado")
	}
}
