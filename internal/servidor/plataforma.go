package servidor

import (
	"net/http"
	"strings"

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
