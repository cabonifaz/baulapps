package servidor

import (
	"context"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"unicode"

	"github.com/cabonifaz/baulapps/internal/apps"
	"github.com/cabonifaz/baulapps/internal/middleware"
	"github.com/cabonifaz/baulapps/internal/vistas"
)

const (
	rutaConfigBaul = "/configuracion/baul"
	// consultasALaVez acota cuántas apps se consultan en paralelo por cada carga del baúl.
	consultasALaVez = 4

	filtroTodas = "todas"
	filtroCon   = "con"
	filtroSin   = "sin"
)

// tarjetaDeApp es una app del baúl con lo que respondió sobre la persona.
type tarjetaDeApp struct {
	apps.AppDeBaul
	Acceso    apps.Acceso
	Iniciales string
	RutaIcono string // "" si la app no tiene ícono
}

// ConAcceso indica si la persona puede abrir la app.
func (t tarjetaDeApp) ConAcceso() bool { return t.Acceso.Estado == apps.ConAcceso }

// Indisponible indica que la app no respondió la consulta.
func (t tarjetaDeApp) Indisponible() bool { return t.Acceso.Estado == apps.Indisponible }

// filtroDeBaul es un enlace de la barra de filtros del baúl.
type filtroDeBaul struct {
	Texto  string
	Ruta   string
	Activo bool
}

type datosBaul struct {
	Filtros   []filtroDeBaul
	ConAcceso []tarjetaDeApp
	SinAcceso []tarjetaDeApp
	Filtro    string
	Busqueda  string
	HayApps   bool // el tenant tiene al menos una app en su baúl
}

// Vacio indica que, con el filtro y la búsqueda actuales, no hay nada que mostrar.
func (d datosBaul) Vacio() bool { return len(d.ConAcceso)+len(d.SinAcceso) == 0 }

// inicioTenant es el baúl: las apps del tenant y el acceso de la persona en cada una.
func (s *Servidor) inicioTenant(w http.ResponseWriter, r *http.Request) {
	lista, err := s.apps.DeBaul(r.Context(), tenantID(r))
	if err != nil {
		s.errorInterno(w, r, err)
		return
	}
	ocultar, err := s.apps.OcultarSinAcceso(r.Context(), tenantID(r))
	if err != nil {
		s.errorInterno(w, r, err)
		return
	}
	datos := datosBaul{
		Filtro:   filtroValido(r.URL.Query().Get("filtro")),
		Busqueda: strings.TrimSpace(r.URL.Query().Get("buscar")),
		HayApps:  len(lista) > 0,
	}
	datos.Filtros = filtrosDeBaul(r, datos.Filtro, datos.Busqueda)
	for _, tarjeta := range s.tarjetasDe(r, lista) {
		if !coincide(tarjeta.Nombre, datos.Busqueda) {
			continue
		}
		switch {
		case tarjeta.ConAcceso():
			if datos.Filtro != filtroSin {
				datos.ConAcceso = append(datos.ConAcceso, tarjeta)
			}
		case datos.Filtro == filtroCon || (ocultar && !tarjeta.Indisponible()):
			// No se muestra: el filtro pide solo las que tienen acceso, o el tenant oculta las demás.
		default:
			datos.SinAcceso = append(datos.SinAcceso, tarjeta)
		}
	}
	s.vistas.Mostrar(w, r, http.StatusOK, "inicio_tenant", vistas.Pagina{
		Titulo: "Inicio", Seccion: "inicio", Aviso: aviso(r), Datos: datos,
	})
}

// filtrosDeBaul arma los enlaces Todas / Con acceso / Sin acceso conservando la búsqueda.
func filtrosDeBaul(r *http.Request, actual, busqueda string) []filtroDeBaul {
	alcance, _ := middleware.AlcanceDe(r.Context())
	opciones := []struct{ valor, texto string }{
		{filtroTodas, "Todas"}, {filtroCon, "Con acceso"}, {filtroSin, "Sin acceso"},
	}
	filtros := make([]filtroDeBaul, 0, len(opciones))
	for _, opcion := range opciones {
		consulta := url.Values{"filtro": {opcion.valor}}
		if busqueda != "" {
			consulta.Set("buscar", busqueda)
		}
		filtros = append(filtros, filtroDeBaul{
			Texto: opcion.texto, Ruta: alcance.Prefijo + "/?" + consulta.Encode(), Activo: opcion.valor == actual,
		})
	}
	return filtros
}

func rutaDeIcono(r *http.Request, app apps.AppDeBaul) string {
	if app.HuellaIcono == "" {
		return ""
	}
	alcance, _ := middleware.AlcanceDe(r.Context())
	return alcance.Prefijo + "/apps/" + formatoID(app.ID) + "/icono?v=" + app.HuellaIcono[:12]
}

func filtroValido(filtro string) string {
	if filtro == filtroCon || filtro == filtroSin {
		return filtro
	}
	return filtroTodas
}

func coincide(nombre, busqueda string) bool {
	return busqueda == "" || strings.Contains(strings.ToLower(nombre), strings.ToLower(busqueda))
}

// tarjetasDe consulta, para la persona de la solicitud, el acceso en cada app. Usa la
// caché y solo pregunta a las apps cuya respuesta venció, unas pocas a la vez.
func (s *Servidor) tarjetasDe(r *http.Request, lista []apps.AppDeBaul) []tarjetaDeApp {
	ctx := r.Context()
	identidad, _ := middleware.IdentidadDe(ctx)
	tenant := tenantID(r)
	tarjetas := make([]tarjetaDeApp, len(lista))
	turnos := make(chan struct{}, consultasALaVez)
	var espera sync.WaitGroup
	for i, app := range lista {
		tarjetas[i] = tarjetaDeApp{AppDeBaul: app, Iniciales: iniciales(app.Nombre), RutaIcono: rutaDeIcono(r, app)}
		if acceso, hay := s.accesos.Buscar(tenant, identidad.UsuarioID, app.ID); hay {
			tarjetas[i].Acceso = acceso
			continue
		}
		espera.Go(func() {
			turnos <- struct{}{}
			defer func() { <-turnos }()
			acceso := s.accesoEn(ctx, app)
			s.accesos.Guardar(tenant, identidad.UsuarioID, app.ID, acceso)
			tarjetas[i].Acceso = acceso
		})
	}
	espera.Wait()
	return tarjetas
}

// accesoEn pregunta a una app. Si la app falla, la tarjeta queda como no disponible y
// el detalle va al log; el baúl nunca deja de mostrarse por culpa de una app.
func (s *Servidor) accesoEn(ctx context.Context, app apps.AppDeBaul) apps.Acceso {
	acceso, err := s.preguntarAcceso(ctx, app.ClientID, app.URLAcceso, false)
	if err != nil {
		s.logger.WarnContext(ctx, "no se pudo consultar el acceso en la app",
			slog.Int64("app", app.ID), slog.Any("error", err))
		return apps.Acceso{Estado: apps.Indisponible}
	}
	return acceso
}

// iniciales devuelve hasta dos letras para representar a una app sin ícono.
func iniciales(nombre string) string {
	var letras []rune
	for palabra := range strings.FieldsSeq(nombre) {
		primera := []rune(palabra)[0]
		if unicode.IsLetter(primera) || unicode.IsDigit(primera) {
			letras = append(letras, unicode.ToUpper(primera))
		}
		if len(letras) == 2 {
			break
		}
	}
	return string(letras)
}

// --- Configuración del baúl del tenant ---

type datosConfigBaul struct {
	Apps    []apps.AppDeTenant
	Ocultar bool
}

func (s *Servidor) verConfigBaul(w http.ResponseWriter, r *http.Request) {
	s.mostrarConfigBaul(w, r, http.StatusOK, "")
}

func (s *Servidor) mostrarConfigBaul(w http.ResponseWriter, r *http.Request, estado int, mensajeError string) {
	lista, err := s.apps.DeTenant(r.Context(), tenantID(r))
	if err != nil {
		s.errorInterno(w, r, err)
		return
	}
	ocultar, err := s.apps.OcultarSinAcceso(r.Context(), tenantID(r))
	if err != nil {
		s.errorInterno(w, r, err)
		return
	}
	s.vistas.Mostrar(w, r, estado, "config_baul", vistas.Pagina{
		Titulo: "Baúl", Seccion: "baul", Aviso: aviso(r), Error: mensajeError,
		Datos: datosConfigBaul{Apps: lista, Ocultar: ocultar},
	})
}

func (s *Servidor) guardarAppDeBaul(w http.ResponseWriter, r *http.Request) {
	id, ok := idDeRuta(r)
	if !ok {
		s.noEncontrado(w, r)
		return
	}
	if !s.leerFormulario(w, r) {
		return
	}
	err := s.apps.ActualizarDeTenant(r.Context(), tenantID(r), actor(r), apps.AppDeTenant{
		ID: id, Visible: marcado(r, "visible"), Orden: entero(r, "orden"),
		NombreVisible: strings.TrimSpace(r.PostFormValue("nombre_visible")),
	})
	s.responderGuardado(w, r, err, rutaConfigBaul, "guardado", func(mensaje string) {
		s.mostrarConfigBaul(w, r, http.StatusUnprocessableEntity, mensaje)
	})
}

func (s *Servidor) guardarPreferenciaBaul(w http.ResponseWriter, r *http.Request) {
	if !s.leerFormulario(w, r) {
		return
	}
	err := s.apps.GuardarOcultarSinAcceso(r.Context(), tenantID(r), actor(r), marcado(r, "ocultar"))
	s.responderGuardado(w, r, err, rutaConfigBaul, "guardado", func(mensaje string) {
		s.mostrarConfigBaul(w, r, http.StatusUnprocessableEntity, mensaje)
	})
}
