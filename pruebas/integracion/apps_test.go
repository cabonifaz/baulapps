package integracion

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/go-jose/go-jose/v4"
	"github.com/go-jose/go-jose/v4/jwt"

	"github.com/cabonifaz/baulapps/internal/apps"
	"github.com/cabonifaz/baulapps/internal/marca"
	"github.com/cabonifaz/baulapps/internal/middleware"
	"github.com/cabonifaz/baulapps/internal/tenants"
)

// borrarApps elimina las apps de prueba cuyo nombre empieza con el prefijo.
func borrarApps(t *testing.T, prefijo string) {
	t.Helper()
	ctx, cancelar := contexto()
	defer cancelar()
	for _, tabla := range []string{"tenant_apps", "app_secretos", "app_redirect_uris"} {
		sentencia := "DELETE FROM " + tabla + " WHERE app_id IN (SELECT id FROM apps WHERE nombre LIKE ?)"
		if _, err := bdMigracion.ExecContext(ctx, sentencia, prefijo+"%"); err != nil {
			t.Fatalf("limpiar %s: %v", tabla, err)
		}
	}
	if _, err := bdMigracion.ExecContext(ctx, "DELETE FROM apps WHERE nombre LIKE ?", prefijo+"%"); err != nil {
		t.Fatalf("limpiar apps: %v", err)
	}
}

// appDePrueba arma una app confidencial válida que consulta el acceso en urlAcceso.
func appDePrueba(nombre, urlAcceso string) apps.App {
	return apps.App{
		ClientID: apps.NuevoClientID(), Nombre: nombre, Descripcion: "App de prueba", Tipo: apps.TipoConfidencial,
		URLInicio: "https://app.example/", URLAcceso: urlAcceso,
		RedirectURIs: []string{"https://app.example/auth/callback"},
	}
}

// registrarApp crea una app con el SP real y devuelve su identificador.
func registrarApp(t *testing.T, a apps.App) int64 {
	t.Helper()
	ctx, cancelar := contexto()
	defer cancelar()
	_, hash := apps.NuevoSecreto()
	id, err := apps.NuevoRepositorio(bdApp).Crear(ctx, tenants.IDPlataforma, actorDePrueba, a, hash)
	if err != nil {
		t.Fatalf("crear app %s: %v", a.Nombre, err)
	}
	return id
}

// activarApp deja la app probada, activa y habilitada para los tenants indicados.
func activarApp(t *testing.T, id int64, codigos ...string) {
	t.Helper()
	ctx, cancelar := contexto()
	defer cancelar()
	repositorio := apps.NuevoRepositorio(bdApp)
	if err := repositorio.RegistrarPrueba(ctx, tenants.IDPlataforma, actorDePrueba, id, true, "ok"); err != nil {
		t.Fatal(err)
	}
	if err := repositorio.CambiarEstado(ctx, tenants.IDPlataforma, actorDePrueba, id, apps.EstadoActiva); err != nil {
		t.Fatal(err)
	}
	for _, codigo := range codigos {
		if err := repositorio.HabilitarTenant(ctx, tenants.IDPlataforma, actorDePrueba, id, codigo, true); err != nil {
			t.Fatal(err)
		}
	}
}

func TestSPRegistroDeApps(t *testing.T) {
	borrarApps(t, "IT Reg")
	t.Cleanup(func() { borrarApps(t, "IT Reg") })
	idAcme := crearTenant(t, "it-reg-acme", "Acme", tenants.EstadoActivo)
	ctx, cancelar := contexto()
	defer cancelar()
	repositorio := apps.NuevoRepositorio(bdApp)
	_, hash := apps.NuevoSecreto()

	base := appDePrueba("IT Reg Nómina", "https://app.example/api/sso/access")
	id := registrarApp(t, base)

	rechazos := map[string]func(a *apps.App){
		"APP_NOMBRE_INVALIDO":         func(a *apps.App) { a.Nombre = "x" },
		"APP_NOMBRE_DUPLICADO":        func(a *apps.App) { a.Nombre = base.Nombre },
		"APP_TIPO_INVALIDO":           func(a *apps.App) { a.Tipo = "secreta" },
		"APP_CLIENT_ID_INVALIDO":      func(a *apps.App) { a.ClientID = "corto" },
		"APP_URL_INICIO_INVALIDA":     func(a *apps.App) { a.URLInicio = "ftp://app.example/" },
		"APP_URL_LOGOUT_INVALIDA":     func(a *apps.App) { a.URLLogout = "javascript:alert(1)" },
		"APP_URL_ACCESO_INVALIDA":     func(a *apps.App) { a.URLAcceso = "" },
		"APP_REDIRECT_URIS_INVALIDAS": func(a *apps.App) { a.RedirectURIs = []string{} },
		"APP_REDIRECT_URI_INVALIDA":   func(a *apps.App) { a.RedirectURIs = []string{"https://app.example/cb#fragmento"} },
		"APP_REDIRECT_URI_DUPLICADA":  func(a *apps.App) { a.RedirectURIs = []string{"https://app.example/cb", "https://app.example/cb"} },
	}
	for codigo, alterar := range rechazos {
		otra := appDePrueba("IT Reg Otra", "https://app.example/api/sso/access")
		alterar(&otra)
		_, err := repositorio.Crear(ctx, tenants.IDPlataforma, actorDePrueba, otra, hash)
		exigirCodigo(t, err, codigo)
	}
	_, err := repositorio.Crear(ctx, tenants.IDPlataforma, actorDePrueba, appDePrueba("IT Reg Sin Secreto", "https://app.example/a"), "")
	exigirCodigo(t, err, "APP_SECRETO_INVALIDO")
	publica := appDePrueba("IT Reg Pública", "https://app.example/a")
	publica.Tipo = apps.TipoPublica
	_, err = repositorio.Crear(ctx, tenants.IDPlataforma, actorDePrueba, publica, hash)
	exigirCodigo(t, err, "APP_SECRETO_INVALIDO")
	idPublica, err := repositorio.Crear(ctx, tenants.IDPlataforma, actorDePrueba, publica, "")
	if err != nil {
		t.Fatal(err)
	}

	guardada, err := repositorio.Obtener(ctx, tenants.IDPlataforma, id)
	if err != nil || guardada.ClientID != base.ClientID || guardada.Activa() || guardada.Probada ||
		len(guardada.RedirectURIs) != 1 || guardada.RedirectURIs[0] != base.RedirectURIs[0] {
		t.Fatalf("app guardada: %+v, %v", guardada, err)
	}

	// No se activa sin probar la conexión; después sí.
	exigirCodigo(t, repositorio.CambiarEstado(ctx, tenants.IDPlataforma, actorDePrueba, id, apps.EstadoActiva), "APP_SIN_PROBAR")
	if err := repositorio.RegistrarPrueba(ctx, tenants.IDPlataforma, actorDePrueba, id, false, "falló"); err != nil {
		t.Fatal(err)
	}
	exigirCodigo(t, repositorio.CambiarEstado(ctx, tenants.IDPlataforma, actorDePrueba, id, apps.EstadoActiva), "APP_SIN_PROBAR")
	activarApp(t, id)

	// Cambiar la dirección de consulta obliga a probar de nuevo.
	guardada.URLAcceso = "https://app.example/api/v2/sso/access"
	guardada.RedirectURIs = []string{"https://app.example/a", "https://app.example/b"}
	if err := repositorio.Actualizar(ctx, tenants.IDPlataforma, actorDePrueba, guardada); err != nil {
		t.Fatal(err)
	}
	cambiada, _ := repositorio.Obtener(ctx, tenants.IDPlataforma, id)
	if cambiada.Activa() || cambiada.Probada || len(cambiada.RedirectURIs) != 2 {
		t.Fatalf("tras cambiar la URL de acceso: %+v", cambiada)
	}

	// Secretos: rotar deja el anterior en gracia; revocar es inmediato.
	_, nuevoHash := apps.NuevoSecreto()
	exigirCodigo(t, repositorio.RotarSecreto(ctx, tenants.IDPlataforma, actorDePrueba, id, nuevoHash, 500), "APP_GRACIA_INVALIDA")
	exigirCodigo(t, repositorio.RotarSecreto(ctx, tenants.IDPlataforma, actorDePrueba, idPublica, nuevoHash, 24), "APP_ES_PUBLICA")
	if err := repositorio.RotarSecreto(ctx, tenants.IDPlataforma, actorDePrueba, id, nuevoHash, 24); err != nil {
		t.Fatal(err)
	}
	secretos, err := repositorio.Secretos(ctx, tenants.IDPlataforma, id)
	if err != nil || len(secretos) != 2 || secretos[0].Situacion != "vigente" || secretos[1].Situacion != "en_gracia" {
		t.Fatalf("secretos tras rotar: %+v, %v", secretos, err)
	}
	if err := repositorio.RevocarSecreto(ctx, tenants.IDPlataforma, actorDePrueba, id, secretos[1].ID); err != nil {
		t.Fatal(err)
	}
	exigirCodigo(t, repositorio.RevocarSecreto(ctx, tenants.IDPlataforma, actorDePrueba, id, secretos[1].ID), "APP_SECRETO_NO_ENCONTRADO")
	exigirCodigo(t, repositorio.RevocarSecreto(ctx, tenants.IDPlataforma, actorDePrueba, idPublica, secretos[0].ID), "APP_SECRETO_NO_ENCONTRADO")
	if err := repositorio.RevocarSecreto(ctx, tenants.IDPlataforma, actorDePrueba, id, secretos[0].ID); err != nil {
		t.Fatal(err)
	}
	if err := repositorio.RegistrarPrueba(ctx, tenants.IDPlataforma, actorDePrueba, id, true, "ok"); err != nil {
		t.Fatal(err)
	}
	exigirCodigo(t, repositorio.CambiarEstado(ctx, tenants.IDPlataforma, actorDePrueba, id, apps.EstadoActiva), "APP_SIN_SECRETO")

	// En la base solo queda la huella del secreto, nunca el secreto.
	var hashes int
	if err := bdMigracion.QueryRowContext(ctx,
		"SELECT COUNT(*) FROM app_secretos WHERE app_id = ? AND hash NOT REGEXP '^[0-9a-f]{64}$'", id).Scan(&hashes); err != nil || hashes != 0 {
		t.Fatalf("secretos con formato inesperado: %d, %v", hashes, err)
	}

	// Ningún tenant común puede administrar apps, aunque llame al SP con su propio id.
	_, err = repositorio.Crear(ctx, idAcme, actorDePrueba, appDePrueba("IT Reg Intrusa", "https://app.example/a"), hash)
	exigirCodigo(t, err, "NO_AUTORIZADO")
	_, _, err = repositorio.Listar(ctx, idAcme, "", 1, 25)
	exigirCodigo(t, err, "NO_AUTORIZADO")
	_, err = repositorio.Obtener(ctx, idAcme, id)
	exigirCodigo(t, err, "NO_AUTORIZADO")
	_, err = repositorio.Secretos(ctx, idAcme, id)
	exigirCodigo(t, err, "NO_AUTORIZADO")
	exigirCodigo(t, repositorio.CambiarEstado(ctx, idAcme, actorDePrueba, id, apps.EstadoInactiva), "NO_AUTORIZADO")
	exigirCodigo(t, repositorio.RotarSecreto(ctx, idAcme, actorDePrueba, id, nuevoHash, 1), "NO_AUTORIZADO")
	exigirCodigo(t, repositorio.RevocarSecreto(ctx, idAcme, actorDePrueba, id, secretos[0].ID), "NO_AUTORIZADO")
	exigirCodigo(t, repositorio.RegistrarPrueba(ctx, idAcme, actorDePrueba, id, true, "ok"), "NO_AUTORIZADO")
	exigirCodigo(t, repositorio.HabilitarTenant(ctx, idAcme, actorDePrueba, id, "it-reg-acme", true), "NO_AUTORIZADO")
	_, err = repositorio.TenantsHabilitados(ctx, idAcme, id)
	exigirCodigo(t, err, "NO_AUTORIZADO")
}

func TestAppsAisladasEntreTenants(t *testing.T) {
	borrarApps(t, "IT Ais")
	t.Cleanup(func() { borrarApps(t, "IT Ais") })
	idAcme := crearTenant(t, "it-ais-acme", "Acme", tenants.EstadoActivo)
	idGlobex := crearTenant(t, "it-ais-globex", "Globex", tenants.EstadoActivo)
	ctx, cancelar := contexto()
	defer cancelar()
	repositorio := apps.NuevoRepositorio(bdApp)

	id := registrarApp(t, appDePrueba("IT Ais Nómina", "https://app.example/api/sso/access"))
	icono, err := marca.ProcesarImagen(marca.TipoIcono, imagenPNG(t, 32, 32))
	if err != nil {
		t.Fatal(err)
	}
	if err := repositorio.GuardarIcono(ctx, tenants.IDPlataforma, actorDePrueba, id, icono); err != nil {
		t.Fatal(err)
	}
	exigirCodigo(t, repositorio.GuardarIcono(ctx, idAcme, actorDePrueba, id, icono), "NO_AUTORIZADO")
	exigirCodigo(t, repositorio.HabilitarTenant(ctx, tenants.IDPlataforma, actorDePrueba, id, "no-existe", true), "TENANT_NO_ENCONTRADO")
	activarApp(t, id, "it-ais-acme")

	deAcme, err := repositorio.DeBaul(ctx, idAcme)
	if err != nil || len(deAcme) != 1 || deAcme[0].ID != id {
		t.Fatalf("baúl de Acme: %+v, %v", deAcme, err)
	}
	if deGlobex, _ := repositorio.DeBaul(ctx, idGlobex); len(deGlobex) != 0 {
		t.Fatalf("Globex ve una app que no tiene habilitada: %+v", deGlobex)
	}
	if lista, _ := repositorio.DeTenant(ctx, idGlobex); len(lista) != 0 {
		t.Fatalf("Globex lista apps ajenas: %+v", lista)
	}
	if _, _, err := repositorio.Icono(ctx, idAcme, id); err != nil {
		t.Fatalf("Acme debe ver el ícono: %v", err)
	}
	if _, _, err := repositorio.Icono(ctx, idGlobex, id); err == nil {
		t.Fatal("Globex no debe ver el ícono de una app que no tiene habilitada")
	}

	// Cada tenant presenta la app a su manera; el otro no puede tocarla.
	ajena := apps.AppDeTenant{ID: id, Visible: true, Orden: 1, NombreVisible: "Robada"}
	exigirCodigo(t, repositorio.ActualizarDeTenant(ctx, idGlobex, actorDePrueba, ajena), "APP_NO_HABILITADA")
	propia := apps.AppDeTenant{ID: id, Visible: true, Orden: 5, NombreVisible: "Planilla Acme"}
	if err := repositorio.ActualizarDeTenant(ctx, idAcme, actorDePrueba, propia); err != nil {
		t.Fatal(err)
	}
	exigirCodigo(t, repositorio.ActualizarDeTenant(ctx, idAcme, actorDePrueba,
		apps.AppDeTenant{ID: id, Visible: true, Orden: 5000}), "APP_ORDEN_INVALIDO")
	if deAcme, _ = repositorio.DeBaul(ctx, idAcme); deAcme[0].Nombre != "Planilla Acme" {
		t.Fatalf("nombre visible: %+v", deAcme)
	}

	// La preferencia de ocultar es de cada tenant.
	if err := repositorio.GuardarOcultarSinAcceso(ctx, idAcme, actorDePrueba, true); err != nil {
		t.Fatal(err)
	}
	ocultaAcme, _ := repositorio.OcultarSinAcceso(ctx, idAcme)
	ocultaGlobex, _ := repositorio.OcultarSinAcceso(ctx, idGlobex)
	if !ocultaAcme || ocultaGlobex {
		t.Fatalf("ocultar: acme=%v globex=%v", ocultaAcme, ocultaGlobex)
	}

	// Ocultar la app, desactivarla o quitar la habilitación la saca del baúl.
	propia.Visible = false
	if err := repositorio.ActualizarDeTenant(ctx, idAcme, actorDePrueba, propia); err != nil {
		t.Fatal(err)
	}
	if deAcme, _ = repositorio.DeBaul(ctx, idAcme); len(deAcme) != 0 {
		t.Fatalf("una app oculta sigue en el baúl: %+v", deAcme)
	}
	propia.Visible = true
	_ = repositorio.ActualizarDeTenant(ctx, idAcme, actorDePrueba, propia)
	if err := repositorio.CambiarEstado(ctx, tenants.IDPlataforma, actorDePrueba, id, apps.EstadoInactiva); err != nil {
		t.Fatal(err)
	}
	if deAcme, _ = repositorio.DeBaul(ctx, idAcme); len(deAcme) != 0 {
		t.Fatalf("una app inactiva sigue en el baúl: %+v", deAcme)
	}
	if err := repositorio.HabilitarTenant(ctx, tenants.IDPlataforma, actorDePrueba, id, "it-ais-acme", false); err != nil {
		t.Fatal(err)
	}
	if lista, _ := repositorio.DeTenant(ctx, idAcme); len(lista) != 0 {
		t.Fatalf("la app sigue habilitada tras quitarla: %+v", lista)
	}
}

// appFalsa simula una aplicación integrada: verifica el token de servicio con las
// llaves públicas de Baúl y responde según el tenant de la persona.
type appFalsa struct {
	servidor  *httptest.Server
	consultas atomic.Int32
	reclamos  atomic.Value // último map[string]any recibido
}

func nuevaAppFalsa(t *testing.T, baul http.Handler, clientID *string, tenantConAcceso string) *appFalsa {
	t.Helper()
	falsa := &appFalsa{}
	falsa.servidor = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		falsa.consultas.Add(1)
		reclamos, ok := verificarToken(baul, r, *clientID)
		if !ok {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		falsa.reclamos.Store(reclamos)
		w.Header().Set("Content-Type", "application/json")
		if reclamos["tenant_codigo"] == tenantConAcceso {
			_, _ = io.WriteString(w, `{"acceso":true,"rol":"Analista de planillas"}`)
			return
		}
		_, _ = io.WriteString(w, `{"acceso":false}`)
	}))
	t.Cleanup(falsa.servidor.Close)
	return falsa
}

// verificarToken hace lo que debe hacer una app real: firma, emisor, audiencia y vigencia.
func verificarToken(baul http.Handler, r *http.Request, clientID string) (map[string]any, bool) {
	crudo, hay := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	if !hay || r.Method != http.MethodPost {
		return nil, false
	}
	var llaves jose.JSONWebKeySet
	if err := json.Unmarshal(ver(baul, "/.well-known/jwks.json", anonimo).Body.Bytes(), &llaves); err != nil {
		return nil, false
	}
	token, err := jwt.ParseSigned(crudo, []jose.SignatureAlgorithm{jose.RS256})
	if err != nil {
		return nil, false
	}
	var (
		comunes jwt.Claims
		propios map[string]any
	)
	if err := token.Claims(llaves, &comunes, &propios); err != nil {
		return nil, false
	}
	esperado := jwt.Expected{Issuer: emisorDePrueba, AnyAudience: jwt.Audience{clientID}, Time: time.Now()}
	if err := comunes.Validate(esperado); err != nil || comunes.Expiry.Time().Sub(comunes.IssuedAt.Time()) > 2*time.Minute {
		return nil, false
	}
	return propios, true
}

func TestBaulConsultaElAccesoEnCadaApp(t *testing.T) {
	borrarApps(t, "IT Baúl")
	t.Cleanup(func() { borrarApps(t, "IT Baúl") })
	idAcme := crearTenant(t, "it-baul-acme", "Acme", tenants.EstadoActivo)
	idGlobex := crearTenant(t, "it-baul-globex", "Globex", tenants.EstadoActivo)
	handler := handlerDePrueba(t, "", io.Discard)
	super := persona{middleware.RolSuperAdmin, tenants.IDPlataforma}
	usuarioAcme := persona{middleware.RolUsuario, idAcme}
	usuarioGlobex := persona{middleware.RolUsuario, idGlobex}

	exigirTexto(t, ver(handler, "/t/it-baul-acme/", usuarioAcme), "Tu baúl aún está vacío")

	// Alta por la pantalla: muestra el secreto una sola vez y el bloque de variables.
	var clientID string
	falsa := nuevaAppFalsa(t, handler, &clientID, "it-baul-acme")
	alta := publicar(handler, "/t/plataforma/plataforma/apps", super, url.Values{
		"nombre": {"IT Baúl Nómina"}, "descripcion": {"Planillas y boletas"}, "tipo": {apps.TipoConfidencial},
		"url_inicio": {"https://nomina.example/"}, "url_acceso": {falsa.servidor.URL + "/api/sso/access"},
		"redirect_uris": {"https://nomina.example/auth/callback\r\n"},
	})
	exigirEstado(t, alta, http.StatusOK)
	exigirTexto(t, alta, "no se volverá a mostrar")
	exigirTexto(t, alta, "BAUL_CLIENT_SECRET="+apps.PrefijoSecreto)
	exigirTexto(t, alta, "BAUL_JWKS_URL="+emisorDePrueba+"/.well-known/jwks.json")

	ctx, cancelar := contexto()
	defer cancelar()
	repositorio := apps.NuevoRepositorio(bdApp)
	lista, _, err := repositorio.Listar(ctx, tenants.IDPlataforma, "IT Baúl Nómina", 1, 25)
	if err != nil || len(lista) != 1 {
		t.Fatalf("listado tras el alta: %+v, %v", lista, err)
	}
	id := lista[0].ID
	registrada, _ := repositorio.Obtener(ctx, tenants.IDPlataforma, id)
	clientID = registrada.ClientID
	rutaApp := "/t/plataforma/plataforma/apps/" + strconv.FormatInt(id, 10)

	ficha := ver(handler, rutaApp, super)
	exigirEstado(t, ficha, http.StatusOK)
	if strings.Contains(ficha.Body.String(), "BAUL_CLIENT_SECRET="+apps.PrefijoSecreto) {
		t.Fatal("la ficha de la app volvió a mostrar el secreto")
	}

	// Activar exige probar la conexión; la prueba llega a la app con un token válido.
	sinProbar := publicar(handler, rutaApp+"/estado", super, url.Values{"estado": {apps.EstadoActiva}})
	exigirEstado(t, sinProbar, http.StatusUnprocessableEntity)
	exigirTexto(t, sinProbar, "debes probar la conexión")
	exigirRedireccion(t, publicar(handler, rutaApp+"/probar", super, nil), rutaApp+"?aviso=prueba-ok")
	if reclamos, _ := falsa.reclamos.Load().(map[string]any); reclamos["prueba"] != true || reclamos["uso"] != "acceso" {
		t.Fatalf("reclamos de la prueba: %+v", reclamos)
	}
	exigirRedireccion(t, publicar(handler, rutaApp+"/estado", super, url.Values{"estado": {apps.EstadoActiva}}), rutaApp+"?aviso=app-activa")
	for _, codigo := range []string{"it-baul-acme", "it-baul-globex"} {
		exigirEstado(t, publicar(handler, rutaApp+"/tenants", super, url.Values{"codigo": {codigo}, "accion": {"habilitar"}}), http.StatusSeeOther)
	}

	// Una segunda app que no responde: el baúl igual se muestra.
	caida := appDePrueba("IT Baúl Caída", "http://127.0.0.1:1/api/sso/access")
	activarApp(t, registrarApp(t, caida), "it-baul-acme")

	antes := falsa.consultas.Load()
	baulAcme := ver(handler, "/t/it-baul-acme/", usuarioAcme)
	exigirEstado(t, baulAcme, http.StatusOK)
	for _, texto := range []string{"IT Baúl Nómina", "Analista de planillas", `href="https://nomina.example/"`, "Abrir",
		"IT Baúl Caída", "No pudimos consultar esta aplicación"} {
		exigirTexto(t, baulAcme, texto)
	}
	if reclamos, _ := falsa.reclamos.Load().(map[string]any); reclamos["tenant_id"] != float64(idAcme) || reclamos["prueba"] != nil {
		t.Fatalf("reclamos de la consulta: %+v", reclamos)
	}

	// La respuesta se recuerda unos minutos: recargar no vuelve a consultar a la app.
	ver(handler, "/t/it-baul-acme/", usuarioAcme)
	if consultas := falsa.consultas.Load() - antes; consultas != 1 {
		t.Fatalf("la app recibió %d consultas en dos cargas; se esperaba 1", consultas)
	}

	// En Globex la misma app responde que la persona no está registrada.
	baulGlobex := ver(handler, "/t/it-baul-globex/", usuarioGlobex)
	exigirTexto(t, baulGlobex, "Tu usuario no está registrado en esta aplicación.")
	if cuerpo := baulGlobex.Body.String(); strings.Contains(cuerpo, "Analista de planillas") ||
		strings.Contains(cuerpo, "nomina.example") || strings.Contains(cuerpo, "IT Baúl Caída") {
		t.Fatal("el baúl de Globex muestra datos de acceso o apps de Acme")
	}

	// Filtros y buscador.
	if conAcceso := ver(handler, "/t/it-baul-acme/?filtro=con", usuarioAcme).Body.String(); !strings.Contains(conAcceso, "IT Baúl Nómina") ||
		strings.Contains(conAcceso, "IT Baúl Caída") {
		t.Fatal("el filtro Con acceso no filtró")
	}
	if sinAcceso := ver(handler, "/t/it-baul-acme/?filtro=sin", usuarioAcme).Body.String(); strings.Contains(sinAcceso, "Analista de planillas") ||
		!strings.Contains(sinAcceso, "IT Baúl Caída") {
		t.Fatal("el filtro Sin acceso no filtró")
	}
	exigirTexto(t, ver(handler, "/t/it-baul-acme/?buscar=zzz", usuarioAcme), "No hay aplicaciones que coincidan")

	// El administrador de Globex oculta las apps sin acceso: su baúl queda sin tarjetas.
	adminGlobex := persona{middleware.RolAdminTenant, idGlobex}
	exigirTexto(t, ver(handler, "/t/it-baul-globex/configuracion/baul", adminGlobex), "IT Baúl Nómina")
	exigirEstado(t, publicar(handler, "/t/it-baul-globex/configuracion/baul/preferencias", adminGlobex, url.Values{"ocultar": {"1"}}), http.StatusSeeOther)
	if oculto := ver(handler, "/t/it-baul-globex/", usuarioGlobex).Body.String(); strings.Contains(oculto, "no está registrado") {
		t.Fatal("el baúl sigue mostrando apps sin acceso pese a la preferencia del tenant")
	}

	// El administrador de Acme renombra la app; no puede tocar la presentación de otra que no tiene.
	rutaPresentacion := "/t/it-baul-acme/configuracion/baul/apps/" + strconv.FormatInt(id, 10)
	adminAcme := persona{middleware.RolAdminTenant, idAcme}
	exigirEstado(t, publicar(handler, rutaPresentacion, adminAcme,
		url.Values{"visible": {"1"}, "orden": {"2"}, "nombre_visible": {"Mi planilla"}}), http.StatusSeeOther)
	exigirTexto(t, ver(handler, "/t/it-baul-acme/", usuarioAcme), "Mi planilla")
	ajena := publicar(handler, "/t/it-baul-globex/configuracion/baul/apps/999999999", adminGlobex, url.Values{"orden": {"1"}})
	exigirEstado(t, ajena, http.StatusUnprocessableEntity)
	exigirTexto(t, ajena, "no está habilitada para este tenant")

	// Rotar por la pantalla muestra un secreto nuevo; desactivar saca la app de los baúles.
	rotado := publicar(handler, rutaApp+"/secreto", super, url.Values{"gracia_horas": {"24"}})
	exigirEstado(t, rotado, http.StatusOK)
	exigirTexto(t, rotado, "BAUL_CLIENT_SECRET="+apps.PrefijoSecreto)
	exigirEstado(t, publicar(handler, rutaApp+"/estado", super, url.Values{"estado": {apps.EstadoInactiva}}), http.StatusSeeOther)
	if cuerpo := ver(handler, "/t/it-baul-acme/", usuarioAcme).Body.String(); strings.Contains(cuerpo, "Mi planilla") {
		t.Fatal("una app desactivada sigue en el baúl")
	}

	bitacora := ver(handler, "/t/plataforma/configuracion/auditoria", super)
	for _, accion := range []string{"app.crear", "app.probar", "app.cambiar_estado", "app.secreto.rotar", "app.tenant.habilitar"} {
		exigirTexto(t, bitacora, accion)
	}
}
