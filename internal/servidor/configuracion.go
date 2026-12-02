package servidor

import (
	"net/http"
	"strings"

	"github.com/cabonifaz/baulapps/internal/acceso"

	"github.com/cabonifaz/baulapps/internal/auditoria"
	"github.com/cabonifaz/baulapps/internal/tenants"
	"github.com/cabonifaz/baulapps/internal/vistas"
)

// responderGuardado cierra un POST de configuración: redirige si salió bien, vuelve a
// mostrar el formulario con el mensaje si fue un rechazo de negocio, o muestra un 500.
func (s *Servidor) responderGuardado(w http.ResponseWriter, r *http.Request, err error, ruta, claveAviso string, reintentar func(mensaje string)) {
	if err == nil {
		s.redirigir(w, r, ruta, claveAviso)
		return
	}
	if texto, esNegocio := textoNegocio(err); esNegocio {
		reintentar(texto)
		return
	}
	s.errorInterno(w, r, err)
}

// --- Identidad ---

func (s *Servidor) verIdentidad(w http.ResponseWriter, r *http.Request) {
	identidad, err := s.tenants.Identidad(r.Context(), tenantID(r))
	if err != nil {
		s.errorInterno(w, r, err)
		return
	}
	s.mostrarIdentidad(w, r, http.StatusOK, identidad, "")
}

func (s *Servidor) mostrarIdentidad(w http.ResponseWriter, r *http.Request, estado int, identidad tenants.Identidad, mensajeError string) {
	s.vistas.Mostrar(w, r, estado, "config_identidad", vistas.Pagina{
		Titulo: "Identidad", Seccion: "identidad", Aviso: aviso(r), Error: mensajeError, Datos: identidad,
	})
}

func (s *Servidor) guardarIdentidad(w http.ResponseWriter, r *http.Request) {
	if !s.leerFormulario(w, r) {
		return
	}
	actual, err := s.tenants.Identidad(r.Context(), tenantID(r))
	if err != nil {
		s.errorInterno(w, r, err)
		return
	}
	actual.Nombre = strings.TrimSpace(r.PostFormValue("nombre"))
	actual.RazonSocial = strings.TrimSpace(r.PostFormValue("razon_social"))
	actual.RUC = strings.TrimSpace(r.PostFormValue("ruc"))

	err = s.tenants.ActualizarIdentidad(r.Context(), tenantID(r), actor(r), actual)
	if err == nil {
		s.directorio.Olvidar()
	}
	s.responderGuardado(w, r, err, "/configuracion/identidad", "guardado", func(mensaje string) {
		s.mostrarIdentidad(w, r, http.StatusUnprocessableEntity, actual, mensaje)
	})
}

// --- Preferencias ---

func (s *Servidor) verPreferencias(w http.ResponseWriter, r *http.Request) {
	preferencias, err := s.tenants.Preferencias(r.Context(), tenantID(r))
	if err != nil {
		s.errorInterno(w, r, err)
		return
	}
	s.mostrarPreferencias(w, r, http.StatusOK, preferencias, "")
}

func (s *Servidor) mostrarPreferencias(w http.ResponseWriter, r *http.Request, estado int, p tenants.Preferencias, mensajeError string) {
	s.vistas.Mostrar(w, r, estado, "config_preferencias", vistas.Pagina{
		Titulo: "Preferencias", Seccion: "preferencias", Aviso: aviso(r), Error: mensajeError, Datos: p,
	})
}

func (s *Servidor) guardarPreferencias(w http.ResponseWriter, r *http.Request) {
	if !s.leerFormulario(w, r) {
		return
	}
	preferencias := tenants.Preferencias{
		ZonaHoraria: strings.TrimSpace(r.PostFormValue("zona_horaria")),
		Idioma:      r.PostFormValue("idioma"),
	}
	err := s.tenants.ActualizarPreferencias(r.Context(), tenantID(r), actor(r), preferencias)
	s.responderGuardado(w, r, err, "/configuracion/preferencias", "guardado", func(mensaje string) {
		s.mostrarPreferencias(w, r, http.StatusUnprocessableEntity, preferencias, mensaje)
	})
}

// --- Seguridad ---

func (s *Servidor) verSeguridad(w http.ResponseWriter, r *http.Request) {
	seguridad, err := s.tenants.Seguridad(r.Context(), tenantID(r))
	if err != nil {
		s.errorInterno(w, r, err)
		return
	}
	s.mostrarSeguridad(w, r, http.StatusOK, seguridad, "")
}

func (s *Servidor) mostrarSeguridad(w http.ResponseWriter, r *http.Request, estado int, seg tenants.Seguridad, mensajeError string) {
	s.vistas.Mostrar(w, r, estado, "config_seguridad", vistas.Pagina{
		Titulo: "Seguridad", Seccion: "seguridad", Aviso: aviso(r), Error: mensajeError, Datos: seg,
	})
}

func (s *Servidor) guardarSeguridad(w http.ResponseWriter, r *http.Request) {
	if !s.leerFormulario(w, r) {
		return
	}
	seguridad := tenants.Seguridad{
		MFAObligatorio:         marcado(r, "mfa_obligatorio"),
		SesionMinutos:          entero(r, "sesion_minutos"),
		ClaveLongitudMinima:    entero(r, "clave_longitud_minima"),
		ClaveRequiereMayuscula: marcado(r, "clave_requiere_mayuscula"),
		ClaveRequiereNumero:    marcado(r, "clave_requiere_numero"),
		ClaveRequiereSimbolo:   marcado(r, "clave_requiere_simbolo"),
		MaxIntentos:            entero(r, "max_intentos"),
		BloqueoMinutos:         entero(r, "bloqueo_minutos"),
	}
	err := s.tenants.ActualizarSeguridad(r.Context(), tenantID(r), actor(r), seguridad)
	s.responderGuardado(w, r, err, "/configuracion/seguridad", "guardado", func(mensaje string) {
		s.mostrarSeguridad(w, r, http.StatusUnprocessableEntity, seguridad, mensaje)
	})
}

// --- Campos personalizados ---

type datosCampos struct {
	Lista []tenants.Campo
	Nuevo tenants.Campo
}

func (s *Servidor) verCampos(w http.ResponseWriter, r *http.Request) {
	s.mostrarCampos(w, r, http.StatusOK, tenants.Campo{Tipo: "texto"}, "")
}

func (s *Servidor) mostrarCampos(w http.ResponseWriter, r *http.Request, estado int, nuevo tenants.Campo, mensajeError string) {
	lista, err := s.tenants.Campos(r.Context(), tenantID(r))
	if err != nil {
		s.errorInterno(w, r, err)
		return
	}
	s.vistas.Mostrar(w, r, estado, "config_campos", vistas.Pagina{
		Titulo: "Campos personalizados", Seccion: "campos", Aviso: aviso(r), Error: mensajeError,
		Datos: datosCampos{Lista: lista, Nuevo: nuevo},
	})
}

func campoDeFormulario(r *http.Request) tenants.Campo {
	return tenants.Campo{
		Clave:       strings.TrimSpace(r.PostFormValue("clave")),
		Etiqueta:    strings.TrimSpace(r.PostFormValue("etiqueta")),
		Tipo:        r.PostFormValue("tipo"),
		Opciones:    tenants.OpcionesDesdeTexto(r.PostFormValue("opciones")),
		Obligatorio: marcado(r, "obligatorio"),
		Orden:       entero(r, "orden"),
		Activo:      marcado(r, "activo"),
	}
}

func (s *Servidor) crearCampo(w http.ResponseWriter, r *http.Request) {
	if !s.leerFormulario(w, r) {
		return
	}
	nuevo := campoDeFormulario(r)
	_, err := s.tenants.CrearCampo(r.Context(), tenantID(r), actor(r), nuevo)
	s.responderGuardado(w, r, err, "/configuracion/campos", "creado", func(mensaje string) {
		s.mostrarCampos(w, r, http.StatusUnprocessableEntity, nuevo, mensaje)
	})
}

func (s *Servidor) guardarCampo(w http.ResponseWriter, r *http.Request) {
	id, ok := idDeRuta(r)
	if !ok {
		s.noEncontrado(w, r)
		return
	}
	if !s.leerFormulario(w, r) {
		return
	}
	campo := campoDeFormulario(r)
	campo.ID = id
	err := s.tenants.ActualizarCampo(r.Context(), tenantID(r), actor(r), campo)
	s.responderGuardado(w, r, err, "/configuracion/campos", "guardado", func(mensaje string) {
		s.mostrarCampos(w, r, http.StatusUnprocessableEntity, tenants.Campo{Tipo: "texto"}, mensaje)
	})
}

func (s *Servidor) eliminarCampo(w http.ResponseWriter, r *http.Request) {
	id, ok := idDeRuta(r)
	if !ok {
		s.noEncontrado(w, r)
		return
	}
	err := s.tenants.EliminarCampo(r.Context(), tenantID(r), actor(r), id)
	s.responderGuardado(w, r, err, "/configuracion/campos", "eliminado", func(mensaje string) {
		s.mostrarCampos(w, r, http.StatusUnprocessableEntity, tenants.Campo{Tipo: "texto"}, mensaje)
	})
}

// --- Auditoría ---

type datosAuditoria struct {
	Lista      []auditoria.Registro
	Paginacion paginacion
	Busqueda   string // la bitácora no tiene buscador; lo usa la plantilla de paginación
}

func (s *Servidor) verAuditoria(w http.ResponseWriter, r *http.Request) {
	pagina := numeroDePagina(r)
	lista, total, err := s.auditoria.Listar(r.Context(), tenantID(r), pagina, tamanoPagina)
	if err != nil {
		s.errorInterno(w, r, err)
		return
	}
	s.vistas.Mostrar(w, r, http.StatusOK, "config_auditoria", vistas.Pagina{
		Titulo: "Auditoría", Seccion: "auditoria",
		Datos: datosAuditoria{Lista: lista, Paginacion: nuevaPaginacion(pagina, total)},
	})
}

type datosEventos struct {
	Lista      []acceso.Evento
	Paginacion paginacion
	Busqueda   string // sin buscador; lo usa la plantilla de paginación
}

func (s *Servidor) verEventos(w http.ResponseWriter, r *http.Request) {
	pagina := numeroDePagina(r)
	lista, total, err := s.acceso.Eventos(r.Context(), tenantID(r), pagina, tamanoPagina)
	if err != nil {
		s.errorInterno(w, r, err)
		return
	}
	s.vistas.Mostrar(w, r, http.StatusOK, "config_eventos", vistas.Pagina{
		Titulo: "Eventos de seguridad", Seccion: "eventos",
		Datos: datosEventos{Lista: lista, Paginacion: nuevaPaginacion(pagina, total)},
	})
}
