package servidor

import (
	"net/http"

	"github.com/cabonifaz/baulapps/internal/acceso"
	"github.com/cabonifaz/baulapps/internal/middleware"
	"github.com/cabonifaz/baulapps/internal/tenants"
	"github.com/cabonifaz/baulapps/internal/vistas"
)

type datosCuenta struct {
	Correo    string
	MFAActivo bool
	Politica  tenants.Seguridad
}

type datosMFA struct {
	Activo      bool
	Pendiente   bool
	Obligatorio bool
	Secreto     string // solo mientras está pendiente, para cargarlo a mano
}

func (s *Servidor) verCuenta(w http.ResponseWriter, r *http.Request) {
	s.mostrarCuenta(w, r, http.StatusOK, "")
}

func (s *Servidor) mostrarCuenta(w http.ResponseWriter, r *http.Request, estado int, mensajeError string) {
	politica, err := s.tenants.Seguridad(r.Context(), tenantID(r))
	if err != nil {
		s.errorInterno(w, r, err)
		return
	}
	sesion, _ := sesionDe(r.Context())
	identidad, _ := middleware.IdentidadDe(r.Context())
	s.vistas.Mostrar(w, r, estado, "cuenta", vistas.Pagina{
		Titulo: "Mi cuenta", Seccion: "cuenta", Aviso: aviso(r), Error: mensajeError,
		Datos: datosCuenta{Correo: identidad.Correo, MFAActivo: sesion.MFAActivo, Politica: politica},
	})
}

// cambiarClave exige la contraseña actual, guarda la nueva y cierra las demás sesiones.
func (s *Servidor) cambiarClave(w http.ResponseWriter, r *http.Request) {
	if !s.leerFormulario(w, r) {
		return
	}
	identidad, _ := middleware.IdentidadDe(r.Context())
	sesion, _ := sesionDe(r.Context())
	candidato, existe, err := s.acceso.BuscarCandidato(r.Context(), tenantID(r), identidad.Correo)
	if err != nil {
		s.errorInterno(w, r, err)
		return
	}
	if !existe || !acceso.VerificarClave(r.PostFormValue("actual"), candidato.Hash) {
		if err := s.acceso.RegistrarFallo(r.Context(), tenantID(r), identidad.UsuarioID, actor(r),
			"contraseña actual incorrecta al cambiarla"); err != nil {
			s.errorInterno(w, r, err)
			return
		}
		s.mostrarCuenta(w, r, http.StatusUnprocessableEntity, "La contraseña actual no es correcta.")
		return
	}
	hashClave, err := s.claveNueva(r)
	if err == nil {
		err = s.acceso.CambiarClave(r.Context(), tenantID(r), identidad.UsuarioID, actor(r), hashClave, sesion.IDHash)
	}
	if texto, esNegocio := textoNegocio(err); esNegocio {
		s.mostrarCuenta(w, r, http.StatusUnprocessableEntity, texto)
		return
	}
	if err != nil {
		s.errorInterno(w, r, err)
		return
	}
	s.redirigir(w, r, "/cuenta", "clave-cambiada")
}

func (s *Servidor) verMFA(w http.ResponseWriter, r *http.Request) {
	s.mostrarMFA(w, r, http.StatusOK, "")
}

func (s *Servidor) mostrarMFA(w http.ResponseWriter, r *http.Request, estado int, mensajeError string) {
	sesion, _ := sesionDe(r.Context())
	datos := datosMFA{Activo: sesion.MFAActivo, Obligatorio: sesion.MFAObligatorio}
	if !datos.Activo {
		secreto, pendiente, err := s.secretoPendiente(r, sesion.UsuarioID)
		if err != nil {
			s.errorInterno(w, r, err)
			return
		}
		datos.Pendiente, datos.Secreto = pendiente, secreto
	}
	s.vistas.Mostrar(w, r, estado, "cuenta_mfa", vistas.Pagina{
		Titulo: "Verificación en dos pasos", Seccion: "cuenta", Aviso: aviso(r), Error: mensajeError, Datos: datos,
	})
}

// secretoPendiente devuelve el secreto TOTP que el usuario todavía no confirmó.
func (s *Servidor) secretoPendiente(r *http.Request, usuarioID int64) (string, bool, error) {
	mfa, hay, err := s.acceso.MFA(r.Context(), tenantID(r), usuarioID)
	if err != nil || !hay || mfa.Confirmado {
		return "", false, err
	}
	secreto, err := s.caja.Abrir(mfa.SecretoCifrado, contextoMFA(tenantID(r), usuarioID))
	if err != nil {
		return "", false, err
	}
	return string(secreto), true, nil
}

// iniciarMFA genera un secreto nuevo y lo guarda cifrado, a la espera del primer código.
func (s *Servidor) iniciarMFA(w http.ResponseWriter, r *http.Request) {
	sesion, _ := sesionDe(r.Context())
	alcance, _ := middleware.AlcanceDe(r.Context())
	secreto, err := acceso.NuevoSecretoTOTP(alcance.Tenant.Nombre, sesion.Correo)
	if err != nil {
		s.errorInterno(w, r, err)
		return
	}
	sellado := s.caja.Sellar([]byte(secreto), contextoMFA(tenantID(r), sesion.UsuarioID))
	err = s.acceso.GuardarMFAPendiente(r.Context(), tenantID(r), sesion.UsuarioID, sellado)
	if texto, esNegocio := textoNegocio(err); esNegocio {
		s.mostrarMFA(w, r, http.StatusUnprocessableEntity, texto)
		return
	}
	if err != nil {
		s.errorInterno(w, r, err)
		return
	}
	s.redirigir(w, r, rutaConfigurarMFA, "")
}

// qrMFA dibuja el código QR del secreto pendiente. Una vez confirmado ya no se muestra.
func (s *Servidor) qrMFA(w http.ResponseWriter, r *http.Request) {
	sesion, _ := sesionDe(r.Context())
	alcance, _ := middleware.AlcanceDe(r.Context())
	secreto, pendiente, err := s.secretoPendiente(r, sesion.UsuarioID)
	if err != nil {
		s.errorInterno(w, r, err)
		return
	}
	if !pendiente {
		s.noEncontrado(w, r)
		return
	}
	imagen, err := acceso.QRDeTOTP(alcance.Tenant.Nombre, sesion.Correo, secreto)
	if err != nil {
		s.errorInterno(w, r, err)
		return
	}
	w.Header().Set("Content-Type", "image/png")
	_, _ = w.Write(imagen)
}

// confirmarMFA activa el segundo factor con el primer código y renueva la sesión.
func (s *Servidor) confirmarMFA(w http.ResponseWriter, r *http.Request) {
	sesion, _ := sesionDe(r.Context())
	if sesion.MFAActivo {
		s.mostrarMFA(w, r, http.StatusUnprocessableEntity, mensajesNegocio["MFA_YA_ACTIVO"])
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
		s.mostrarMFA(w, r, http.StatusUnprocessableEntity, mensajeCodigoMFA)
		return
	}
	s.promoverSesion(w, r, sesion, rutaConfigurarMFA, "mfa-activo")
}
