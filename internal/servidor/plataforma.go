package servidor

import (
	"errors"
	"net/http"
	"strings"

	"github.com/cabonifaz/baulapps/internal/acceso"
	"github.com/cabonifaz/baulapps/internal/middleware"
	"github.com/cabonifaz/baulapps/internal/tenants"
	"github.com/cabonifaz/baulapps/internal/vistas"
)

type datosTenants struct {
	Lista      []tenants.Resumen
	Busqueda   string
	Paginacion paginacion
	Nuevo      tenants.Identidad
}

func (s *Servidor) verTenants(w http.ResponseWriter, r *http.Request) {
	s.mostrarTenants(w, r, http.StatusOK, tenants.Identidad{}, "")
}

func (s *Servidor) mostrarTenants(w http.ResponseWriter, r *http.Request, estado int, nuevo tenants.Identidad, mensajeError string) {
	busqueda := strings.TrimSpace(r.URL.Query().Get("buscar"))
	pagina := numeroDePagina(r)
	lista, total, err := s.tenants.Listar(r.Context(), tenantID(r), busqueda, pagina, tamanoPagina)
	if err != nil {
		s.errorInterno(w, r, err)
		return
	}
	s.vistas.Mostrar(w, r, estado, "plataforma_tenants", vistas.Pagina{
		Titulo:  "Tenants",
		Seccion: "tenants",
		Aviso:   aviso(r),
		Error:   mensajeError,
		Datos:   datosTenants{Lista: lista, Busqueda: busqueda, Paginacion: nuevaPaginacion(pagina, total), Nuevo: nuevo},
	})
}

func (s *Servidor) crearTenant(w http.ResponseWriter, r *http.Request) {
	if !s.leerFormulario(w, r) {
		return
	}
	nuevo := tenants.Identidad{
		Codigo:      strings.TrimSpace(r.PostFormValue("codigo")),
		Nombre:      strings.TrimSpace(r.PostFormValue("nombre")),
		RazonSocial: strings.TrimSpace(r.PostFormValue("razon_social")),
		RUC:         strings.TrimSpace(r.PostFormValue("ruc")),
	}
	if _, err := s.tenants.Crear(r.Context(), tenantID(r), actor(r), nuevo); err != nil {
		if texto, esNegocio := textoNegocio(err); esNegocio {
			s.mostrarTenants(w, r, http.StatusUnprocessableEntity, nuevo, texto)
			return
		}
		s.errorInterno(w, r, err)
		return
	}
	s.redirigir(w, r, "/plataforma/tenants", "creado")
}

func (s *Servidor) cambiarEstadoTenant(w http.ResponseWriter, r *http.Request) {
	objetivo, ok := idDeRuta(r)
	if !ok {
		s.noEncontrado(w, r)
		return
	}
	if !s.leerFormulario(w, r) {
		return
	}
	estado := r.PostFormValue("estado")
	if err := s.tenants.CambiarEstado(r.Context(), tenantID(r), actor(r), objetivo, estado); err != nil {
		if texto, esNegocio := textoNegocio(err); esNegocio {
			s.mostrarTenants(w, r, http.StatusUnprocessableEntity, tenants.Identidad{}, texto)
			return
		}
		s.errorInterno(w, r, err)
		return
	}
	s.directorio.Olvidar()
	claveAviso := "activado"
	if estado == tenants.EstadoSuspendido {
		claveAviso = "suspendido"
	}
	s.redirigir(w, r, "/plataforma/tenants", claveAviso)
}

type datosAdministrador struct {
	Tenant tenants.Identidad
	Correo string
	Nombre string
}

// tenantDeRuta carga el tenant sobre el que opera el super administrador.
func (s *Servidor) tenantDeRuta(w http.ResponseWriter, r *http.Request) (tenants.Identidad, bool) {
	id, ok := idDeRuta(r)
	if !ok || id == tenants.IDPlataforma {
		s.noEncontrado(w, r)
		return tenants.Identidad{}, false
	}
	destino, err := s.tenants.Identidad(r.Context(), id)
	if errors.Is(err, tenants.ErrNoEncontrado) {
		s.noEncontrado(w, r)
		return tenants.Identidad{}, false
	}
	if err != nil {
		s.errorInterno(w, r, err)
		return tenants.Identidad{}, false
	}
	return destino, true
}

func (s *Servidor) verAdministradorDeTenant(w http.ResponseWriter, r *http.Request) {
	if destino, ok := s.tenantDeRuta(w, r); ok {
		s.mostrarAdministrador(w, r, http.StatusOK, datosAdministrador{Tenant: destino}, "")
	}
}

func (s *Servidor) mostrarAdministrador(w http.ResponseWriter, r *http.Request, estado int, datos datosAdministrador, mensajeError string) {
	s.vistas.Mostrar(w, r, estado, "plataforma_administrador", vistas.Pagina{
		Titulo: "Crear administrador", Seccion: "tenants", Error: mensajeError, Datos: datos,
	})
}

// crearAdministradorDeTenant da de alta al primer administrador de un tenant y muestra,
// una única vez, el código con el que definirá su contraseña.
func (s *Servidor) crearAdministradorDeTenant(w http.ResponseWriter, r *http.Request) {
	destino, ok := s.tenantDeRuta(w, r)
	if !ok || !s.leerFormulario(w, r) {
		return
	}
	datos := datosAdministrador{
		Tenant: destino,
		Correo: strings.TrimSpace(r.PostFormValue("correo")),
		Nombre: strings.TrimSpace(r.PostFormValue("nombre")),
	}
	codigo, codigoHash := acceso.NuevoCodigo()
	_, err := s.usuarios.CrearAdministradorDeTenant(r.Context(), tenantID(r), actor(r), destino.ID,
		datos.Correo, datos.Nombre, codigoHash, acceso.MinutosCodigo)
	if texto, esNegocio := textoNegocio(err); esNegocio {
		s.mostrarAdministrador(w, r, http.StatusUnprocessableEntity, datos, texto)
		return
	}
	if err != nil {
		s.errorInterno(w, r, err)
		return
	}
	alcance, _ := middleware.AlcanceDe(r.Context())
	s.mostrarCodigo(w, r, datosCodigo{
		Nombre: datos.Nombre, Correo: datos.Correo, Codigo: codigo,
		RutaDefinir: "/t/" + destino.Codigo + "/recuperar", RutaVolver: alcance.Prefijo + "/plataforma/tenants",
	})
}
