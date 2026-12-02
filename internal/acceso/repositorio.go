package acceso

import (
	"context"
	"database/sql"
	"time"

	"github.com/cabonifaz/baulapps/internal/auditoria"
	"github.com/cabonifaz/baulapps/internal/bd"
)

// Candidato es lo que se necesita para verificar la contraseña de quien intenta ingresar.
type Candidato struct {
	UsuarioID     int64
	Hash          string
	PuedeIngresar bool // activo y sin bloqueo temporal
}

// Sesion es una sesión vigente con los datos de su usuario.
type Sesion struct {
	UsuarioID      int64
	Correo         string
	Nombre         string
	Rol            string
	MFAVerificado  bool
	MFAActivo      bool
	MFAObligatorio bool
}

// FaltaCodigoMFA indica que la contraseña fue correcta pero falta el segundo paso.
func (s Sesion) FaltaCodigoMFA() bool { return s.MFAActivo && !s.MFAVerificado }

// FaltaConfigurarMFA indica que el tenant exige MFA y el usuario aún no lo tiene.
func (s Sesion) FaltaConfigurarMFA() bool { return s.MFAObligatorio && !s.MFAActivo }

// Completa indica que la sesión ya da acceso a la aplicación.
func (s Sesion) Completa() bool { return !s.FaltaCodigoMFA() && !s.FaltaConfigurarMFA() }

// EstadoMFA es el segundo factor de un usuario, con el secreto todavía cifrado.
type EstadoMFA struct {
	SecretoCifrado []byte
	Confirmado     bool
	UltimoPaso     uint64
}

// Evento es un registro de seguridad del tenant.
type Evento struct {
	ID      int64
	Fecha   time.Time
	Correo  string
	Evento  string
	Detalle string
	IP      string
}

// Repositorio llama a los SP de acceso.
type Repositorio struct {
	db *sql.DB
}

// NuevoRepositorio crea el repositorio sobre el pool de la aplicación.
func NuevoRepositorio(db *sql.DB) *Repositorio { return &Repositorio{db: db} }

func nulo(id int64) sql.NullInt64 { return sql.NullInt64{Int64: id, Valid: id > 0} }

// BuscarCandidato devuelve el usuario del tenant con ese correo, si existe.
func (r *Repositorio) BuscarCandidato(ctx context.Context, tenantID int64, correo string) (Candidato, bool, error) {
	var c Candidato
	hubo, err := bd.UnaFila(ctx, r.db, "CALL sp_login_buscar(?, ?)", []any{tenantID, correo},
		&c.UsuarioID, &c.Hash, &c.PuedeIngresar)
	return c, hubo, err
}

// RegistrarFallo anota un intento fallido; usuarioID 0 significa correo desconocido.
func (r *Repositorio) RegistrarFallo(ctx context.Context, tenantID, usuarioID int64, actor auditoria.Actor, motivo string) error {
	return bd.Ejecutar(ctx, r.db, "CALL sp_login_registrar_fallo(?, ?, ?, ?, ?)",
		tenantID, nulo(usuarioID), actor.IP, actor.Solicitud, motivo)
}

// CrearSesion abre la sesión tras una contraseña correcta e indica si falta el código MFA.
func (r *Repositorio) CrearSesion(ctx context.Context, tenantID, usuarioID int64, actor auditoria.Actor, idHash, agente string) (bool, error) {
	var requiereMFA bool
	_, err := bd.UnaFila(ctx, r.db, "CALL sp_sesion_crear(?, ?, ?, ?, ?, ?)",
		[]any{tenantID, usuarioID, actor.IP, actor.Solicitud, idHash, agente}, &requiereMFA)
	return requiereMFA, err
}

// Sesion devuelve la sesión vigente de ese tenant, si existe.
func (r *Repositorio) Sesion(ctx context.Context, tenantID int64, idHash string) (Sesion, bool, error) {
	var s Sesion
	hubo, err := bd.UnaFila(ctx, r.db, "CALL sp_sesion_obtener(?, ?)", []any{tenantID, idHash},
		&s.UsuarioID, &s.Correo, &s.Nombre, &s.Rol, &s.MFAVerificado, &s.MFAActivo, &s.MFAObligatorio)
	return s, hubo, err
}

// CerrarSesion elimina la sesión.
func (r *Repositorio) CerrarSesion(ctx context.Context, tenantID int64, actor auditoria.Actor, idHash string) error {
	return bd.Ejecutar(ctx, r.db, "CALL sp_sesion_cerrar(?, ?, ?, ?)", tenantID, actor.IP, actor.Solicitud, idHash)
}

// PromoverSesion reemplaza la sesión por una nueva ya verificada con MFA.
func (r *Repositorio) PromoverSesion(ctx context.Context, tenantID int64, actor auditoria.Actor, hashAnterior, hashNuevo, agente string) error {
	return bd.Ejecutar(ctx, r.db, "CALL sp_sesion_promover(?, ?, ?, ?, ?, ?)",
		tenantID, actor.IP, actor.Solicitud, hashAnterior, hashNuevo, agente)
}

// MFA devuelve el segundo factor del usuario, si lo tiene (confirmado o pendiente).
func (r *Repositorio) MFA(ctx context.Context, tenantID, usuarioID int64) (EstadoMFA, bool, error) {
	var m EstadoMFA
	hubo, err := bd.UnaFila(ctx, r.db, "CALL sp_mfa_obtener(?, ?)", []any{tenantID, usuarioID},
		&m.SecretoCifrado, &m.Confirmado, &m.UltimoPaso)
	return m, hubo, err
}

// GuardarMFAPendiente guarda el secreto cifrado a la espera del primer código.
func (r *Repositorio) GuardarMFAPendiente(ctx context.Context, tenantID, usuarioID int64, secretoCifrado []byte) error {
	return bd.Ejecutar(ctx, r.db, "CALL sp_mfa_guardar_pendiente(?, ?, ?)", tenantID, usuarioID, secretoCifrado)
}

// RegistrarUsoMFA marca el intervalo del código como usado (y activa el MFA si era el primero).
func (r *Repositorio) RegistrarUsoMFA(ctx context.Context, tenantID, usuarioID int64, actor auditoria.Actor, paso uint64) error {
	return bd.Ejecutar(ctx, r.db, "CALL sp_mfa_registrar_uso(?, ?, ?, ?, ?)",
		tenantID, usuarioID, actor.IP, actor.Solicitud, paso)
}

// RestablecerMFA quita el segundo factor de un usuario (acción de administrador).
func (r *Repositorio) RestablecerMFA(ctx context.Context, tenantID int64, actor auditoria.Actor, usuarioID int64) error {
	args := append([]any{tenantID}, actor.Args()...)
	return bd.Ejecutar(ctx, r.db, "CALL sp_mfa_restablecer(?, ?, ?, ?, ?)", append(args, usuarioID)...)
}

// CrearCodigo guarda el hash de un código de acceso nuevo para el usuario.
func (r *Repositorio) CrearCodigo(ctx context.Context, tenantID int64, actor auditoria.Actor, usuarioID int64, codigoHash string) error {
	args := append([]any{tenantID}, actor.Args()...)
	return bd.Ejecutar(ctx, r.db, "CALL sp_codigo_acceso_crear(?, ?, ?, ?, ?, ?, ?)",
		append(args, usuarioID, codigoHash, MinutosCodigo)...)
}

// ConsumirCodigo canjea el código y define la contraseña (ya como hash).
func (r *Repositorio) ConsumirCodigo(ctx context.Context, tenantID int64, actor auditoria.Actor, correo, codigoHash, hashClave string) error {
	return bd.Ejecutar(ctx, r.db, "CALL sp_codigo_acceso_consumir(?, ?, ?, ?, ?, ?)",
		tenantID, actor.IP, actor.Solicitud, correo, codigoHash, hashClave)
}

// CambiarClave guarda la contraseña nueva y cierra las demás sesiones del usuario.
func (r *Repositorio) CambiarClave(ctx context.Context, tenantID, usuarioID int64, actor auditoria.Actor, hashClave, sesionAConservar string) error {
	return bd.Ejecutar(ctx, r.db, "CALL sp_usuario_cambiar_clave(?, ?, ?, ?, ?, ?)",
		tenantID, usuarioID, actor.IP, actor.Solicitud, hashClave, sesionAConservar)
}

// RegistrarEvento anota un evento de seguridad suelto (p. ej. un acceso denegado).
func (r *Repositorio) RegistrarEvento(ctx context.Context, tenantID, usuarioID int64, actor auditoria.Actor, evento, detalle string) error {
	return bd.Ejecutar(ctx, r.db, "CALL sp_evento_seguridad_registrar(?, ?, ?, ?, ?, ?)",
		tenantID, nulo(usuarioID), actor.IP, actor.Solicitud, evento, detalle)
}

// Eventos lista los eventos de seguridad del tenant, del más reciente al más antiguo.
func (r *Repositorio) Eventos(ctx context.Context, tenantID int64, pagina, tamano int) ([]Evento, int, error) {
	var (
		eventos []Evento
		total   int
	)
	err := bd.Filas(ctx, r.db, "CALL sp_evento_seguridad_listar(?, ?, ?)", []any{tenantID, pagina, tamano},
		func(filas *sql.Rows) error {
			var e Evento
			if err := filas.Scan(&e.ID, &e.Fecha, &e.Correo, &e.Evento, &e.Detalle, &e.IP, &total); err != nil {
				return err
			}
			eventos = append(eventos, e)
			return nil
		})
	return eventos, total, err
}
