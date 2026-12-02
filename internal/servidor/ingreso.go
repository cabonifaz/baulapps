package servidor

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/cabonifaz/baulapps/internal/acceso"
	"github.com/cabonifaz/baulapps/internal/bd"
	"github.com/cabonifaz/baulapps/internal/middleware"
	"github.com/cabonifaz/baulapps/internal/tenants"
	"github.com/cabonifaz/baulapps/internal/vistas"
)

// Mensajes deliberadamente genéricos: no revelan si el correo existe, si la cuenta
// está bloqueada ni qué parte del dato falló.
const (
	mensajeIngresoFallido = "Correo o contraseña incorrectos."
	mensajeCodigoMFA      = "El código no es válido. Espera a que tu aplicación muestre uno nuevo e inténtalo otra vez."
	mensajeCodigoAcceso   = "El correo o el código de acceso no son válidos, o el código ya venció."
)

type datosIngreso struct {
	Correo     string
	TextoLogin string
}

type datosRecuperar struct {
	Correo   string
	Politica tenants.Seguridad
}

// contextoMFA ata el secreto cifrado a su tenant y a su usuario.
func contextoMFA(tenantID, usuarioID int64) string {
	return fmt.Sprintf("mfa:%d:%d", tenantID, usuarioID)
}

func (s *Servidor) verIngreso(w http.ResponseWriter, r *http.Request) {
	if _, autenticado := middleware.IdentidadDe(r.Context()); autenticado {
		s.redirigir(w, r, "/", "")
		return
	}
	if sesion, hay := sesionDe(r.Context()); hay {
		s.redirigir(w, r, sesion.pasoPendiente(), "")
		return
	}
	s.mostrarIngreso(w, r, http.StatusOK, "", "")
}

func (s *Servidor) mostrarIngreso(w http.ResponseWriter, r *http.Request, estado int, correo, mensajeError string) {
	datos := datosIngreso{Correo: correo}
	if publicada, err := s.cacheMarca.Publicada(r.Context(), tenantID(r)); err == nil {
		datos.TextoLogin = publicada.TextoLogin
	}
	s.vistas.Mostrar(w, r, estado, "ingresar", vistas.Pagina{
		Titulo: "Ingresar", Aviso: aviso(r), Error: mensajeError, Datos: datos,
	})
}

func (s *Servidor) ingresar(w http.ResponseWriter, r *http.Request) {
	if !s.leerFormulario(w, r) {
		return
	}
	correo := strings.TrimSpace(r.PostFormValue("correo"))
	clave := r.PostFormValue("clave")

	candidato, existe, err := s.acceso.BuscarCandidato(r.Context(), tenantID(r), correo)
	if err != nil {
		s.errorInterno(w, r, err)
		return
	}
	if motivo := motivoDeRechazo(candidato, existe, clave); motivo != "" {
		if err := s.acceso.RegistrarFallo(r.Context(), tenantID(r), candidato.UsuarioID, actor(r), motivo); err != nil {
			s.errorInterno(w, r, err)
			return
		}
		s.mostrarIngreso(w, r, http.StatusUnauthorized, correo, mensajeIngresoFallido)
		return
	}
	s.abrirSesion(w, r, candidato.UsuarioID, correo)
}

// motivoDeRechazo verifica la contraseña y devuelve "" si es correcta. Cuando no hay
// contraseña que verificar gasta el mismo tiempo, para no delatar qué correos existen.
func motivoDeRechazo(candidato acceso.Candidato, existe bool, clave string) string {
	switch {
	case !existe:
		acceso.VerificarSenuelo(clave)
		return "correo desconocido"
	case !candidato.PuedeIngresar || candidato.Hash == "":
		acceso.VerificarSenuelo(clave)
		return "cuenta inactiva, bloqueada o sin contraseña"
	case !acceso.VerificarClave(clave, candidato.Hash):
		return "contraseña incorrecta"
	}
	return ""
}

// abrirSesion crea una sesión con identificador nuevo; la anterior, si había, se cierra.
func (s *Servidor) abrirSesion(w http.ResponseWriter, r *http.Request, usuarioID int64, correo string) {
	if anterior, hay := sesionDe(r.Context()); hay {
		if err := s.acceso.CerrarSesion(r.Context(), tenantID(r), actor(r), anterior.IDHash); err != nil {
			s.errorInterno(w, r, err)
			return
		}
	}
	id, idHash := acceso.NuevaSesion()
	requiereMFA, err := s.acceso.CrearSesion(r.Context(), tenantID(r), usuarioID, actor(r), idHash, r.UserAgent())
	if err != nil {
		if _, esNegocio := bd.CodigoNegocio(err); esNegocio {
			s.mostrarIngreso(w, r, http.StatusUnauthorized, correo, mensajeIngresoFallido)
			return
		}
		s.errorInterno(w, r, err)
		return
	}
	s.ponerCookie(w, r, id)
	if requiereMFA {
		s.redirigir(w, r, rutaCodigoMFA, "")
		return
	}
	s.redirigir(w, r, "/", "")
}

func (s *Servidor) verCodigoMFA(w http.ResponseWriter, r *http.Request) {
	sesion, hay := sesionDe(r.Context())
	if !hay || !sesion.FaltaCodigoMFA() {
		s.redirigir(w, r, "/", "")
		return
	}
	s.vistas.Mostrar(w, r, http.StatusOK, "ingresar_mfa", vistas.Pagina{Titulo: "Verificación en dos pasos"})
}

func (s *Servidor) verificarCodigoMFA(w http.ResponseWriter, r *http.Request) {
	sesion, hay := sesionDe(r.Context())
	if !hay || !sesion.FaltaCodigoMFA() {
		s.vistas.Error(w, r, http.StatusUnauthorized)
		return
	}
	if !s.leerFormulario(w, r) {
		return
	}
	valido, err := s.usarCodigoTOTP(r, sesion.UsuarioID, r.PostFormValue("codigo"))
	if err != nil {
		s.errorInterno(w, r, err)
		return
	}
	if !valido {
		if err := s.acceso.RegistrarFallo(r.Context(), tenantID(r), sesion.UsuarioID, actor(r), "código MFA incorrecto"); err != nil {
			s.errorInterno(w, r, err)
			return
		}
		s.vistas.Mostrar(w, r, http.StatusUnauthorized, "ingresar_mfa",
			vistas.Pagina{Titulo: "Verificación en dos pasos", Error: mensajeCodigoMFA})
		return
	}
	s.promoverSesion(w, r, sesion, "/", "")
}

// usarCodigoTOTP valida el código contra el secreto del usuario y lo marca como usado.
// Devuelve false si el código es incorrecto o ya se usó.
func (s *Servidor) usarCodigoTOTP(r *http.Request, usuarioID int64, codigo string) (bool, error) {
	mfa, hay, err := s.acceso.MFA(r.Context(), tenantID(r), usuarioID)
	if err != nil || !hay {
		return false, err
	}
	secreto, err := s.caja.Abrir(mfa.SecretoCifrado, contextoMFA(tenantID(r), usuarioID))
	if err != nil {
		return false, fmt.Errorf("secreto MFA del usuario %d: %w", usuarioID, err)
	}
	paso, valido := acceso.PasoTOTP(string(secreto), codigo, time.Now())
	if !valido {
		return false, nil
	}
	err = s.acceso.RegistrarUsoMFA(r.Context(), tenantID(r), usuarioID, actor(r), paso)
	if _, esNegocio := bd.CodigoNegocio(err); esNegocio {
		return false, nil
	}
	return err == nil, err
}

// promoverSesion cambia la sesión por una nueva (otro identificador) ya verificada con MFA.
func (s *Servidor) promoverSesion(w http.ResponseWriter, r *http.Request, sesion sesionActual, destino, claveAviso string) {
	id, idHash := acceso.NuevaSesion()
	if err := s.acceso.PromoverSesion(r.Context(), tenantID(r), actor(r), sesion.IDHash, idHash, r.UserAgent()); err != nil {
		if _, esNegocio := bd.CodigoNegocio(err); esNegocio {
			s.quitarCookie(w, r)
			s.redirigir(w, r, rutaIngresar, "")
			return
		}
		s.errorInterno(w, r, err)
		return
	}
	s.ponerCookie(w, r, id)
	s.redirigir(w, r, destino, claveAviso)
}

func (s *Servidor) salir(w http.ResponseWriter, r *http.Request) {
	if sesion, hay := sesionDe(r.Context()); hay {
		if err := s.acceso.CerrarSesion(r.Context(), tenantID(r), actor(r), sesion.IDHash); err != nil {
			s.errorInterno(w, r, err)
			return
		}
	}
	s.quitarCookie(w, r)
	s.redirigir(w, r, rutaIngresar, "salio")
}

func (s *Servidor) verRecuperar(w http.ResponseWriter, r *http.Request) {
	s.mostrarRecuperar(w, r, http.StatusOK, "", "")
}

func (s *Servidor) mostrarRecuperar(w http.ResponseWriter, r *http.Request, estado int, correo, mensajeError string) {
	politica, err := s.tenants.Seguridad(r.Context(), tenantID(r))
	if err != nil {
		s.errorInterno(w, r, err)
		return
	}
	s.vistas.Mostrar(w, r, estado, "recuperar", vistas.Pagina{
		Titulo: "Definir contraseña", Error: mensajeError, Datos: datosRecuperar{Correo: correo, Politica: politica},
	})
}

// recuperar canjea un código de acceso (entregado por un administrador) por una
// contraseña nueva. Sirve para activar la cuenta y para recuperar el acceso.
func (s *Servidor) recuperar(w http.ResponseWriter, r *http.Request) {
	if !s.leerFormulario(w, r) {
		return
	}
	correo := strings.TrimSpace(r.PostFormValue("correo"))
	hashClave, err := s.claveNueva(r)
	if err == nil {
		codigoHash := acceso.HashCodigo(r.PostFormValue("codigo"))
		err = s.acceso.ConsumirCodigo(r.Context(), tenantID(r), actor(r), correo, codigoHash, hashClave)
	}
	if codigo, esNegocio := bd.CodigoNegocio(err); esNegocio {
		texto, _ := textoNegocio(err)
		if codigo == "CODIGO_ACCESO_INVALIDO" {
			texto = mensajeCodigoAcceso
		}
		s.mostrarRecuperar(w, r, http.StatusUnprocessableEntity, correo, texto)
		return
	}
	if err != nil {
		s.errorInterno(w, r, err)
		return
	}
	s.quitarCookie(w, r)
	s.redirigir(w, r, rutaIngresar, "clave-definida")
}

// claveNueva valida la contraseña del formulario (campos "clave" y "confirmar") contra
// la política del tenant y devuelve su hash argon2id.
func (s *Servidor) claveNueva(r *http.Request) (string, error) {
	clave := r.PostFormValue("clave")
	if clave != r.PostFormValue("confirmar") {
		return "", bd.NuevoErrorNegocio("CLAVE_NO_COINCIDE")
	}
	politica, err := s.tenants.Seguridad(r.Context(), tenantID(r))
	if err != nil {
		return "", err
	}
	if err := acceso.ValidarClave(clave, politica); err != nil {
		return "", err
	}
	return acceso.HashClave(clave)
}
