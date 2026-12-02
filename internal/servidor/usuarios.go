package servidor

import (
	"errors"
	"net/http"
	"strings"

	"github.com/cabonifaz/baulapps/internal/acceso"
	"github.com/cabonifaz/baulapps/internal/middleware"
	"github.com/cabonifaz/baulapps/internal/tenants"
	"github.com/cabonifaz/baulapps/internal/usuarios"
	"github.com/cabonifaz/baulapps/internal/vistas"
)

const prefijoCampo = "campo_"

// formularioUsuario son los datos que comparten el alta y la edición de un usuario.
type formularioUsuario struct {
	Usuario         usuarios.Usuario
	Campos          []tenants.Campo
	PuedeCrearSuper bool
}

type datosUsuarios struct {
	Lista      []usuarios.Usuario
	Busqueda   string
	Paginacion paginacion
	Nuevo      formularioUsuario
}

type datosUsuario struct {
	Formulario formularioUsuario
	EsUnoMismo bool
}

// datosCodigo muestra una única vez un código de acceso recién generado.
type datosCodigo struct {
	Nombre      string
	Correo      string
	Codigo      string
	Horas       int
	RutaDefinir string
	RutaVolver  string
}

// camposActivos devuelve los campos personalizados que se piden hoy en el tenant.
func (s *Servidor) camposActivos(r *http.Request) ([]tenants.Campo, error) {
	todos, err := s.tenants.Campos(r.Context(), tenantID(r))
	if err != nil {
		return nil, err
	}
	activos := make([]tenants.Campo, 0, len(todos))
	for _, campo := range todos {
		if campo.Activo {
			activos = append(activos, campo)
		}
	}
	return activos, nil
}

func (s *Servidor) formularioDe(r *http.Request, u usuarios.Usuario) (formularioUsuario, error) {
	campos, err := s.camposActivos(r)
	identidad, _ := middleware.IdentidadDe(r.Context())
	return formularioUsuario{Usuario: u, Campos: campos, PuedeCrearSuper: identidad.EsSuperAdmin()}, err
}

// usuarioDelFormulario lee los datos enviados; los campos personalizados llegan como campo_<clave>.
func usuarioDelFormulario(r *http.Request, campos []tenants.Campo) usuarios.Usuario {
	u := usuarios.Usuario{
		Correo: strings.TrimSpace(r.PostFormValue("correo")),
		Nombre: strings.TrimSpace(r.PostFormValue("nombre")),
		Rol:    r.PostFormValue("rol"),
		Estado: r.PostFormValue("estado"),
		Campos: make(map[string]string, len(campos)),
	}
	for _, campo := range campos {
		u.Campos[campo.Clave] = strings.TrimSpace(r.PostFormValue(prefijoCampo + campo.Clave))
	}
	return u
}

func (s *Servidor) verUsuarios(w http.ResponseWriter, r *http.Request) {
	s.mostrarUsuarios(w, r, http.StatusOK, usuarios.Usuario{Rol: middleware.RolUsuario}, "")
}

func (s *Servidor) mostrarUsuarios(w http.ResponseWriter, r *http.Request, estado int, nuevo usuarios.Usuario, mensajeError string) {
	busqueda := strings.TrimSpace(r.URL.Query().Get("buscar"))
	pagina := numeroDePagina(r)
	lista, total, err := s.usuarios.Listar(r.Context(), tenantID(r), busqueda, pagina, tamanoPagina)
	if err != nil {
		s.errorInterno(w, r, err)
		return
	}
	formulario, err := s.formularioDe(r, nuevo)
	if err != nil {
		s.errorInterno(w, r, err)
		return
	}
	s.vistas.Mostrar(w, r, estado, "usuarios", vistas.Pagina{
		Titulo: "Usuarios", Seccion: "usuarios", Aviso: aviso(r), Error: mensajeError,
		Datos: datosUsuarios{Lista: lista, Busqueda: busqueda, Paginacion: nuevaPaginacion(pagina, total), Nuevo: formulario},
	})
}

func (s *Servidor) crearUsuario(w http.ResponseWriter, r *http.Request) {
	if !s.leerFormulario(w, r) {
		return
	}
	campos, err := s.camposActivos(r)
	if err != nil {
		s.errorInterno(w, r, err)
		return
	}
	nuevo := usuarioDelFormulario(r, campos)
	id, err := s.usuarios.Crear(r.Context(), tenantID(r), actor(r), nuevo)
	if texto, esNegocio := textoNegocio(err); esNegocio {
		s.mostrarUsuarios(w, r, http.StatusUnprocessableEntity, nuevo, texto)
		return
	}
	if err != nil {
		s.errorInterno(w, r, err)
		return
	}
	s.redirigir(w, r, rutaUsuario(id), "usuario-creado")
}

func (s *Servidor) verUsuario(w http.ResponseWriter, r *http.Request) {
	if usuario, ok := s.usuarioDeRuta(w, r); ok {
		s.mostrarUsuario(w, r, http.StatusOK, usuario, "")
	}
}

func (s *Servidor) mostrarUsuario(w http.ResponseWriter, r *http.Request, estado int, usuario usuarios.Usuario, mensajeError string) {
	formulario, err := s.formularioDe(r, usuario)
	if err != nil {
		s.errorInterno(w, r, err)
		return
	}
	identidad, _ := middleware.IdentidadDe(r.Context())
	s.vistas.Mostrar(w, r, estado, "usuario", vistas.Pagina{
		Titulo: usuario.Nombre, Seccion: "usuarios", Aviso: aviso(r), Error: mensajeError,
		Datos: datosUsuario{Formulario: formulario, EsUnoMismo: identidad.UsuarioID == usuario.ID},
	})
}

// usuarioDeRuta carga el usuario de la ruta dentro del tenant de la solicitud; si no
// existe ahí (aunque exista en otro tenant) responde 404.
func (s *Servidor) usuarioDeRuta(w http.ResponseWriter, r *http.Request) (usuarios.Usuario, bool) {
	id, ok := idDeRuta(r)
	if !ok {
		s.noEncontrado(w, r)
		return usuarios.Usuario{}, false
	}
	usuario, err := s.usuarios.Obtener(r.Context(), tenantID(r), id)
	if errors.Is(err, usuarios.ErrNoEncontrado) {
		s.noEncontrado(w, r)
		return usuarios.Usuario{}, false
	}
	if err != nil {
		s.errorInterno(w, r, err)
		return usuarios.Usuario{}, false
	}
	return usuario, true
}

func (s *Servidor) guardarUsuario(w http.ResponseWriter, r *http.Request) {
	actual, ok := s.usuarioDeRuta(w, r)
	if !ok || !s.leerFormulario(w, r) {
		return
	}
	campos, err := s.camposActivos(r)
	if err != nil {
		s.errorInterno(w, r, err)
		return
	}
	cambios := usuarioDelFormulario(r, campos)
	cambios.ID, cambios.Correo = actual.ID, actual.Correo
	cambios.Bloqueado, cambios.TieneClave, cambios.MFAActivo = actual.Bloqueado, actual.TieneClave, actual.MFAActivo

	err = s.usuarios.Actualizar(r.Context(), tenantID(r), actor(r), cambios)
	if texto, esNegocio := textoNegocio(err); esNegocio {
		s.mostrarUsuario(w, r, http.StatusUnprocessableEntity, cambios, texto)
		return
	}
	if err != nil {
		s.errorInterno(w, r, err)
		return
	}
	s.redirigir(w, r, rutaUsuario(actual.ID), "guardado")
}

// generarCodigoAcceso crea un código de un solo uso para que el usuario defina su
// contraseña. Se muestra una única vez: en la base solo queda su sha256.
func (s *Servidor) generarCodigoAcceso(w http.ResponseWriter, r *http.Request) {
	usuario, ok := s.usuarioDeRuta(w, r)
	if !ok {
		return
	}
	codigo, codigoHash := acceso.NuevoCodigo()
	err := s.acceso.CrearCodigo(r.Context(), tenantID(r), actor(r), usuario.ID, codigoHash)
	if texto, esNegocio := textoNegocio(err); esNegocio {
		s.mostrarUsuario(w, r, http.StatusUnprocessableEntity, usuario, texto)
		return
	}
	if err != nil {
		s.errorInterno(w, r, err)
		return
	}
	alcance, _ := middleware.AlcanceDe(r.Context())
	s.mostrarCodigo(w, r, datosCodigo{
		Nombre: usuario.Nombre, Correo: usuario.Correo, Codigo: codigo,
		RutaDefinir: alcance.Prefijo + "/recuperar", RutaVolver: alcance.Prefijo + rutaUsuario(usuario.ID),
	})
}

func (s *Servidor) mostrarCodigo(w http.ResponseWriter, r *http.Request, datos datosCodigo) {
	datos.Horas = acceso.MinutosCodigo / 60
	s.vistas.Mostrar(w, r, http.StatusOK, "codigo_acceso", vistas.Pagina{
		Titulo: "Código de acceso", Seccion: "usuarios", Datos: datos,
	})
}

func (s *Servidor) restablecerMFA(w http.ResponseWriter, r *http.Request) {
	usuario, ok := s.usuarioDeRuta(w, r)
	if !ok {
		return
	}
	err := s.acceso.RestablecerMFA(r.Context(), tenantID(r), actor(r), usuario.ID)
	if texto, esNegocio := textoNegocio(err); esNegocio {
		s.mostrarUsuario(w, r, http.StatusUnprocessableEntity, usuario, texto)
		return
	}
	if err != nil {
		s.errorInterno(w, r, err)
		return
	}
	s.redirigir(w, r, rutaUsuario(usuario.ID), "mfa-restablecido")
}

func rutaUsuario(id int64) string {
	return "/usuarios/" + formatoID(id)
}
