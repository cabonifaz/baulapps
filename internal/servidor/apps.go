package servidor

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"github.com/cabonifaz/baulapps/internal/apps"
	"github.com/cabonifaz/baulapps/internal/llaves"
	"github.com/cabonifaz/baulapps/internal/marca"
	"github.com/cabonifaz/baulapps/internal/middleware"
	"github.com/cabonifaz/baulapps/internal/vistas"
)

const (
	rutaApps         = "/plataforma/apps"
	rutaLlavesJWKS   = "/.well-known/jwks.json"
	graciaPorDefecto = 24
)

// formularioApp son los datos de una app tal como se escriben en pantalla.
type formularioApp struct {
	apps.App
	URIs string // una dirección de retorno por línea
}

type datosApps struct {
	Lista      []apps.Resumen
	Busqueda   string
	Paginacion paginacion
	Nueva      formularioApp
}

type datosApp struct {
	App       apps.App
	Edicion   formularioApp
	Secretos  []apps.Secreto
	Tenants   []apps.TenantHabilitado
	Variables string
	Gracia    int
}

type datosSecreto struct {
	App        apps.App
	Secreto    string
	Variables  string
	RutaVolver string
}

func (s *Servidor) verApps(w http.ResponseWriter, r *http.Request) {
	s.mostrarApps(w, r, http.StatusOK, formularioApp{App: apps.App{Tipo: apps.TipoConfidencial}}, "")
}

func (s *Servidor) mostrarApps(w http.ResponseWriter, r *http.Request, estado int, nueva formularioApp, mensajeError string) {
	busqueda := strings.TrimSpace(r.URL.Query().Get("buscar"))
	pagina := numeroDePagina(r)
	lista, total, err := s.apps.Listar(r.Context(), tenantID(r), busqueda, pagina, tamanoPagina)
	if err != nil {
		s.errorInterno(w, r, err)
		return
	}
	s.vistas.Mostrar(w, r, estado, "plataforma_apps", vistas.Pagina{
		Titulo: "Aplicaciones", Seccion: "apps", Aviso: aviso(r), Error: mensajeError,
		Datos: datosApps{Lista: lista, Busqueda: busqueda, Paginacion: nuevaPaginacion(pagina, total), Nueva: nueva},
	})
}

// appDelFormulario lee los datos comunes al alta y a la edición.
func appDelFormulario(r *http.Request) formularioApp {
	texto := r.PostFormValue("redirect_uris")
	return formularioApp{
		App: apps.App{
			Nombre:       strings.TrimSpace(r.PostFormValue("nombre")),
			Descripcion:  strings.TrimSpace(r.PostFormValue("descripcion")),
			Tipo:         r.PostFormValue("tipo"),
			URLInicio:    strings.TrimSpace(r.PostFormValue("url_inicio")),
			URLLogout:    strings.TrimSpace(r.PostFormValue("url_logout")),
			URLAcceso:    strings.TrimSpace(r.PostFormValue("url_acceso")),
			RedirectURIs: apps.LineasDeURIs(texto),
		},
		URIs: texto,
	}
}

// crearApp registra la app. Si es confidencial muestra su secreto, una única vez.
func (s *Servidor) crearApp(w http.ResponseWriter, r *http.Request) {
	if !s.leerFormulario(w, r) {
		return
	}
	nueva := appDelFormulario(r)
	nueva.ClientID = apps.NuevoClientID()
	secreto, secretoHash := "", ""
	if nueva.Tipo == apps.TipoConfidencial {
		secreto, secretoHash = apps.NuevoSecreto()
	}
	err := apps.Validar(nueva.App, !s.cfg.EsProduccion())
	if err == nil {
		nueva.ID, err = s.apps.Crear(r.Context(), tenantID(r), actor(r), nueva.App, secretoHash)
	}
	if mensaje, esNegocio := textoNegocio(err); esNegocio {
		s.mostrarApps(w, r, http.StatusUnprocessableEntity, nueva, mensaje)
		return
	}
	if err != nil {
		s.errorInterno(w, r, err)
		return
	}
	if secreto == "" {
		s.redirigir(w, r, rutaDeApp(nueva.ID), "app-creada")
		return
	}
	s.mostrarSecreto(w, r, nueva.App, secreto)
}

func rutaDeApp(id int64) string { return rutaApps + "/" + formatoID(id) }

// mostrarSecreto enseña el secreto recién emitido y el bloque de variables para copiar.
// La respuesta no se guarda en caché (Cache-Control: no-store en todas las páginas).
func (s *Servidor) mostrarSecreto(w http.ResponseWriter, r *http.Request, app apps.App, secreto string) {
	alcance, _ := middleware.AlcanceDe(r.Context())
	s.vistas.Mostrar(w, r, http.StatusOK, "app_secreto", vistas.Pagina{
		Titulo: "Secreto de la aplicación", Seccion: "apps",
		Datos: datosSecreto{
			App: app, Secreto: secreto, Variables: s.variablesDe(app, secreto),
			RutaVolver: alcance.Prefijo + rutaDeApp(app.ID),
		},
	})
}

// variablesDe arma el bloque de configuración que el equipo de la app copia a su entorno.
func (s *Servidor) variablesDe(app apps.App, secreto string) string {
	var b strings.Builder
	b.WriteString("BAUL_ISSUER=" + s.cfg.URLPublica + "\n")
	b.WriteString("BAUL_JWKS_URL=" + s.cfg.URLPublica + rutaLlavesJWKS + "\n")
	b.WriteString("BAUL_CLIENT_ID=" + app.ClientID + "\n")
	if app.Confidencial() {
		if secreto == "" {
			secreto = "(se muestra una sola vez al crear la app o al rotar el secreto)" // #nosec G101 -- texto de pantalla
		}
		b.WriteString("BAUL_CLIENT_SECRET=" + secreto + "\n")
	}
	if len(app.RedirectURIs) > 0 {
		b.WriteString("BAUL_REDIRECT_URI=" + app.RedirectURIs[0] + "\n")
	}
	return b.String()
}

// appDeRuta carga la app indicada por {id}.
func (s *Servidor) appDeRuta(w http.ResponseWriter, r *http.Request) (apps.App, bool) {
	id, ok := idDeRuta(r)
	if !ok {
		s.noEncontrado(w, r)
		return apps.App{}, false
	}
	app, err := s.apps.Obtener(r.Context(), tenantID(r), id)
	if errors.Is(err, apps.ErrNoEncontrada) {
		s.noEncontrado(w, r)
		return apps.App{}, false
	}
	if err != nil {
		s.errorInterno(w, r, err)
		return apps.App{}, false
	}
	return app, true
}

func (s *Servidor) verApp(w http.ResponseWriter, r *http.Request) {
	if app, ok := s.appDeRuta(w, r); ok {
		s.mostrarApp(w, r, http.StatusOK, app, formularioApp{App: app, URIs: strings.Join(app.RedirectURIs, "\n")}, "")
	}
}

func (s *Servidor) mostrarApp(w http.ResponseWriter, r *http.Request, estado int, app apps.App, edicion formularioApp, mensajeError string) {
	secretos, err := s.apps.Secretos(r.Context(), tenantID(r), app.ID)
	if err != nil {
		s.errorInterno(w, r, err)
		return
	}
	habilitados, err := s.apps.TenantsHabilitados(r.Context(), tenantID(r), app.ID)
	if err != nil {
		s.errorInterno(w, r, err)
		return
	}
	s.vistas.Mostrar(w, r, estado, "plataforma_app", vistas.Pagina{
		Titulo: app.Nombre, Seccion: "apps", Aviso: aviso(r), Error: mensajeError,
		Datos: datosApp{
			App: app, Edicion: edicion, Secretos: secretos, Tenants: habilitados,
			Variables: s.variablesDe(app, ""), Gracia: graciaPorDefecto,
		},
	})
}

// reintentarApp vuelve a mostrar la ficha de la app con un mensaje de error.
func (s *Servidor) reintentarApp(w http.ResponseWriter, r *http.Request, app apps.App) func(string) {
	return func(mensaje string) {
		s.mostrarApp(w, r, http.StatusUnprocessableEntity, app,
			formularioApp{App: app, URIs: strings.Join(app.RedirectURIs, "\n")}, mensaje)
	}
}

func (s *Servidor) guardarApp(w http.ResponseWriter, r *http.Request) {
	app, ok := s.appDeRuta(w, r)
	if !ok || !s.leerFormulario(w, r) {
		return
	}
	edicion := appDelFormulario(r)
	edicion.ID, edicion.Tipo = app.ID, app.Tipo
	err := apps.Validar(edicion.App, !s.cfg.EsProduccion())
	if err == nil {
		err = s.apps.Actualizar(r.Context(), tenantID(r), actor(r), edicion.App)
	}
	s.responderGuardado(w, r, err, rutaDeApp(app.ID), "guardado", func(mensaje string) {
		s.mostrarApp(w, r, http.StatusUnprocessableEntity, app, edicion, mensaje)
	})
}

func (s *Servidor) subirIconoApp(w http.ResponseWriter, r *http.Request) {
	app, ok := s.appDeRuta(w, r)
	if !ok {
		return
	}
	datos, estado := leerArchivoSubido(r, "archivo")
	if estado != http.StatusOK {
		s.vistas.Error(w, r, estado)
		return
	}
	imagen, err := marca.ProcesarImagen(marca.TipoIcono, datos)
	if err == nil {
		err = s.apps.GuardarIcono(r.Context(), tenantID(r), actor(r), app.ID, imagen)
	}
	s.responderGuardado(w, r, err, rutaDeApp(app.ID), "icono", s.reintentarApp(w, r, app))
}

// probarApp hace una consulta real de acceso a la app, con un token de servicio marcado
// como prueba, y registra el resultado. Sin una prueba exitosa la app no se puede activar.
func (s *Servidor) probarApp(w http.ResponseWriter, r *http.Request) {
	app, ok := s.appDeRuta(w, r)
	if !ok {
		return
	}
	_, errPrueba := s.preguntarAcceso(r.Context(), app.ClientID, app.URLAcceso, true)
	detalle := "ok"
	if errPrueba != nil {
		detalle = motivoDeFalla(errPrueba)
		s.logger.WarnContext(r.Context(), "la prueba de conexión falló",
			slog.Int64("app", app.ID), slog.Any("error", errPrueba))
	}
	if err := s.apps.RegistrarPrueba(r.Context(), tenantID(r), actor(r), app.ID, errPrueba == nil, detalle); err != nil {
		s.errorInterno(w, r, err)
		return
	}
	if errPrueba != nil {
		s.reintentarApp(w, r, app)("La prueba de conexión falló: " + detalle + ".")
		return
	}
	s.redirigir(w, r, rutaDeApp(app.ID), "prueba-ok")
}

// motivoDeFalla describe la falla sin exponer detalle técnico de la red.
func motivoDeFalla(err error) string {
	switch {
	case errors.Is(err, apps.ErrRespuestaInvalida):
		return "la aplicación respondió, pero no con el formato esperado"
	case errors.Is(err, context.DeadlineExceeded):
		return "la aplicación no respondió a tiempo"
	default:
		return "no se pudo conectar con la aplicación"
	}
}

// preguntarAcceso emite un token de servicio para la persona de la solicitud (que viaja en
// el contexto) y consulta a la app.
func (s *Servidor) preguntarAcceso(ctx context.Context, clientID, urlAcceso string, prueba bool) (apps.Acceso, error) {
	identidad, _ := middleware.IdentidadDe(ctx)
	alcance, _ := middleware.AlcanceDe(ctx)
	token, err := s.firmante.TokenDeServicio(ctx, llaves.Consulta{
		Audiencia: clientID, UsuarioID: identidad.UsuarioID, Correo: identidad.Correo, Nombre: identidad.Nombre,
		TenantID: alcance.Tenant.ID, TenantCodigo: alcance.Tenant.Codigo, Prueba: prueba,
	})
	if err != nil {
		return apps.Acceso{}, err
	}
	return s.consultor.Preguntar(ctx, urlAcceso, token)
}

func (s *Servidor) cambiarEstadoApp(w http.ResponseWriter, r *http.Request) {
	app, ok := s.appDeRuta(w, r)
	if !ok || !s.leerFormulario(w, r) {
		return
	}
	estado := r.PostFormValue("estado")
	err := s.apps.CambiarEstado(r.Context(), tenantID(r), actor(r), app.ID, estado)
	claveAviso := "app-inactiva"
	if estado == apps.EstadoActiva {
		claveAviso = "app-activa"
	}
	s.responderGuardado(w, r, err, rutaDeApp(app.ID), claveAviso, s.reintentarApp(w, r, app))
}

// rotarSecretoApp emite un secreto nuevo y lo muestra una única vez.
func (s *Servidor) rotarSecretoApp(w http.ResponseWriter, r *http.Request) {
	app, ok := s.appDeRuta(w, r)
	if !ok || !s.leerFormulario(w, r) {
		return
	}
	gracia, err := strconv.Atoi(r.PostFormValue("gracia_horas"))
	if err != nil {
		gracia = -1 // lo rechaza el stored procedure
	}
	secreto, secretoHash := apps.NuevoSecreto()
	err = s.apps.RotarSecreto(r.Context(), tenantID(r), actor(r), app.ID, secretoHash, gracia)
	if mensaje, esNegocio := textoNegocio(err); esNegocio {
		s.reintentarApp(w, r, app)(mensaje)
		return
	}
	if err != nil {
		s.errorInterno(w, r, err)
		return
	}
	s.mostrarSecreto(w, r, app, secreto)
}

func (s *Servidor) revocarSecretoApp(w http.ResponseWriter, r *http.Request) {
	app, ok := s.appDeRuta(w, r)
	if !ok {
		return
	}
	secretoID, err := strconv.ParseInt(r.PathValue("secreto"), 10, 64)
	if err != nil || secretoID < 1 {
		s.noEncontrado(w, r)
		return
	}
	err = s.apps.RevocarSecreto(r.Context(), tenantID(r), actor(r), app.ID, secretoID)
	s.responderGuardado(w, r, err, rutaDeApp(app.ID), "secreto-revocado", s.reintentarApp(w, r, app))
}

// habilitarTenantApp habilita la app para un tenant o le quita la habilitación. El código
// del tenant destino lo escribe el super administrador; no cambia el tenant de la solicitud.
func (s *Servidor) habilitarTenantApp(w http.ResponseWriter, r *http.Request) {
	app, ok := s.appDeRuta(w, r)
	if !ok || !s.leerFormulario(w, r) {
		return
	}
	habilitar := r.PostFormValue("accion") != "quitar"
	err := s.apps.HabilitarTenant(r.Context(), tenantID(r), actor(r), app.ID, r.PostFormValue("codigo"), habilitar)
	claveAviso := "tenant-quitado"
	if habilitar {
		claveAviso = "tenant-habilitado"
	}
	s.responderGuardado(w, r, err, rutaDeApp(app.ID), claveAviso, s.reintentarApp(w, r, app))
}

// iconoDeApp sirve el ícono de una app a la plataforma y a los tenants que la tienen habilitada.
func (s *Servidor) iconoDeApp(w http.ResponseWriter, r *http.Request) {
	id, ok := idDeRuta(r)
	if !ok {
		s.noEncontrado(w, r)
		return
	}
	contenido, huella, err := s.apps.Icono(r.Context(), tenantID(r), id)
	if errors.Is(err, apps.ErrNoEncontrada) {
		s.noEncontrado(w, r)
		return
	}
	if err != nil {
		s.errorInterno(w, r, err)
		return
	}
	w.Header().Set("ETag", `"`+huella+`"`)
	w.Header().Set("Cache-Control", "private, max-age=300")
	if r.Header.Get("If-None-Match") == `"`+huella+`"` {
		w.WriteHeader(http.StatusNotModified)
		return
	}
	w.Header().Set("Content-Type", "image/png")
	// PNG re-codificado por la aplicación y verificado por el SP; se sirve como image/png con nosniff.
	_, _ = w.Write(contenido) // #nosec G705
}

// llavesPublicas publica las llaves con las que las apps verifican los tokens de Baúl.
func (s *Servidor) llavesPublicas(w http.ResponseWriter, r *http.Request) {
	conjunto, err := s.firmante.JWKS(r.Context())
	if err != nil {
		s.errorInterno(w, r, err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "public, max-age=300")
	// Las apps leen las llaves desde su servidor y, si hace falta, desde otro origen.
	w.Header().Set("Cross-Origin-Resource-Policy", "cross-origin")
	_, _ = w.Write(conjunto) // #nosec G705 -- JSON generado por go-jose solo con llaves públicas
}
