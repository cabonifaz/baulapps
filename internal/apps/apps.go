// Package apps registra las aplicaciones que usan el SSO, sus secretos y su habilitación
// por tenant, y consulta en cada app si una persona tiene acceso.
package apps

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/cabonifaz/baulapps/internal/auditoria"
	"github.com/cabonifaz/baulapps/internal/bd"
	"github.com/cabonifaz/baulapps/internal/marca"
)

// Tipos de app según pueda o no guardar un secreto.
const (
	TipoConfidencial = "confidencial"
	TipoPublica      = "publica"
)

// Estados de una app.
const (
	EstadoActiva   = "activa"
	EstadoInactiva = "inactiva"
)

// ErrNoEncontrada indica que la app (o su ícono) no existe para quien la pide.
var ErrNoEncontrada = errors.New("app no encontrada")

// App son los datos de registro de una aplicación.
type App struct {
	ID           int64
	ClientID     string
	Nombre       string
	Descripcion  string
	Tipo         string
	URLInicio    string
	URLLogout    string
	URLAcceso    string
	Estado       string
	Probada      bool
	HuellaIcono  string
	RedirectURIs []string
}

// Activa indica si la app ya atiende a los tenants.
func (a App) Activa() bool { return a.Estado == EstadoActiva }

// Confidencial indica si la app usa secreto.
func (a App) Confidencial() bool { return a.Tipo == TipoConfidencial }

// Resumen es una fila del listado de apps.
type Resumen struct {
	ID      int64
	Nombre  string
	Tipo    string
	Estado  string
	Probada bool
	Tenants int
}

// Activa indica si la app listada está activa.
func (r Resumen) Activa() bool { return r.Estado == EstadoActiva }

// Secreto describe un secreto emitido, sin su valor.
type Secreto struct {
	ID        int64
	Creado    time.Time
	Expira    time.Time
	Situacion string // vigente | en_gracia | vencido | revocado
}

// Revocable indica si el secreto todavía sirve y por lo tanto puede revocarse.
func (s Secreto) Revocable() bool { return s.Situacion == "vigente" || s.Situacion == "en_gracia" }

// TenantHabilitado es un tenant que puede usar la app.
type TenantHabilitado struct {
	ID      int64
	Codigo  string
	Nombre  string
	Visible bool
}

// AppDeTenant es una app habilitada para un tenant y cómo la presenta su baúl.
type AppDeTenant struct {
	ID            int64
	Nombre        string
	Descripcion   string
	Estado        string
	Visible       bool
	Orden         int
	NombreVisible string
}

// Activa indica si la app ya puede aparecer en el baúl.
func (a AppDeTenant) Activa() bool { return a.Estado == EstadoActiva }

// AppDeBaul es una app que el baúl del tenant muestra a sus usuarios.
type AppDeBaul struct {
	ID          int64
	ClientID    string
	Nombre      string
	Descripcion string
	URLInicio   string
	URLAcceso   string
	HuellaIcono string
}

// Repositorio llama a los stored procedures de apps.
type Repositorio struct {
	db *sql.DB
}

// NuevoRepositorio crea el repositorio sobre el pool de la aplicación.
func NuevoRepositorio(db *sql.DB) *Repositorio { return &Repositorio{db: db} }

func argumentos(tenantID int64, actor auditoria.Actor, resto ...any) []any {
	return append(append([]any{tenantID}, actor.Args()...), resto...)
}

// Crear registra una app. secretoHash es "" para una app pública.
func (r *Repositorio) Crear(ctx context.Context, plataformaID int64, actor auditoria.Actor, a App, secretoHash string) (int64, error) {
	uris, err := json.Marshal(a.RedirectURIs)
	if err != nil {
		return 0, fmt.Errorf("codificar direcciones de retorno: %w", err)
	}
	args := argumentos(plataformaID, actor, a.ClientID, a.Nombre, a.Descripcion, a.Tipo, a.URLInicio, a.URLLogout,
		a.URLAcceso, string(uris), sql.NullString{String: secretoHash, Valid: secretoHash != ""})
	return bd.EjecutarConID(ctx, r.db, "CALL sp_app_crear(?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, @p_id)", args...)
}

// Actualizar modifica los datos de una app y reemplaza sus direcciones de retorno.
func (r *Repositorio) Actualizar(ctx context.Context, plataformaID int64, actor auditoria.Actor, a App) error {
	uris, err := json.Marshal(a.RedirectURIs)
	if err != nil {
		return fmt.Errorf("codificar direcciones de retorno: %w", err)
	}
	args := argumentos(plataformaID, actor, a.ID, a.Nombre, a.Descripcion, a.URLInicio, a.URLLogout, a.URLAcceso, string(uris))
	return bd.Ejecutar(ctx, r.db, "CALL sp_app_actualizar(?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)", args...)
}

// Listar devuelve una página de apps y el total.
func (r *Repositorio) Listar(ctx context.Context, plataformaID int64, busqueda string, pagina, tamano int) ([]Resumen, int, error) {
	var (
		lista []Resumen
		total int
	)
	err := bd.Filas(ctx, r.db, "CALL sp_app_listar(?, ?, ?, ?)", []any{plataformaID, busqueda, pagina, tamano},
		func(filas *sql.Rows) error {
			var a Resumen
			if err := filas.Scan(&a.ID, &a.Nombre, &a.Tipo, &a.Estado, &a.Probada, &a.Tenants, &total); err != nil {
				return err
			}
			lista = append(lista, a)
			return nil
		})
	return lista, total, err
}

// Obtener devuelve una app con sus direcciones de retorno.
func (r *Repositorio) Obtener(ctx context.Context, plataformaID, appID int64) (App, error) {
	var (
		a    App
		uris string
	)
	hubo, err := bd.UnaFila(ctx, r.db, "CALL sp_app_obtener(?, ?)", []any{plataformaID, appID},
		&a.ID, &a.ClientID, &a.Nombre, &a.Descripcion, &a.Tipo, &a.URLInicio, &a.URLLogout, &a.URLAcceso,
		&a.Estado, &a.Probada, &a.HuellaIcono, &uris)
	if err != nil {
		return App{}, err
	}
	if !hubo {
		return App{}, ErrNoEncontrada
	}
	if err := json.Unmarshal([]byte(uris), &a.RedirectURIs); err != nil {
		return App{}, fmt.Errorf("leer direcciones de retorno: %w", err)
	}
	return a, nil
}

// GuardarIcono guarda el ícono ya procesado por marca.ProcesarImagen.
func (r *Repositorio) GuardarIcono(ctx context.Context, plataformaID int64, actor auditoria.Actor, appID int64, img marca.Imagen) error {
	args := argumentos(plataformaID, actor, appID, img.Contenido, img.SHA256, img.Ancho, img.Alto)
	return bd.Ejecutar(ctx, r.db, "CALL sp_app_icono_guardar(?, ?, ?, ?, ?, ?, ?, ?, ?)", args...)
}

// Icono devuelve el PNG del ícono si el tenant puede ver la app.
func (r *Repositorio) Icono(ctx context.Context, tenantID, appID int64) (contenido []byte, huella string, err error) {
	hubo, err := bd.UnaFila(ctx, r.db, "CALL sp_app_icono_obtener(?, ?)", []any{tenantID, appID}, &contenido, &huella)
	if err != nil {
		return nil, "", err
	}
	if !hubo {
		return nil, "", ErrNoEncontrada
	}
	return contenido, huella, nil
}

// RegistrarPrueba guarda el resultado de "Probar conexión".
func (r *Repositorio) RegistrarPrueba(ctx context.Context, plataformaID int64, actor auditoria.Actor, appID int64, exitosa bool, detalle string) error {
	args := argumentos(plataformaID, actor, appID, exitosa, detalle)
	return bd.Ejecutar(ctx, r.db, "CALL sp_app_registrar_prueba(?, ?, ?, ?, ?, ?, ?)", args...)
}

// CambiarEstado activa o desactiva una app.
func (r *Repositorio) CambiarEstado(ctx context.Context, plataformaID int64, actor auditoria.Actor, appID int64, estado string) error {
	args := argumentos(plataformaID, actor, appID, estado)
	return bd.Ejecutar(ctx, r.db, "CALL sp_app_cambiar_estado(?, ?, ?, ?, ?, ?)", args...)
}

// RotarSecreto emite un secreto nuevo y deja los anteriores con periodo de gracia.
func (r *Repositorio) RotarSecreto(ctx context.Context, plataformaID int64, actor auditoria.Actor, appID int64, secretoHash string, graciaHoras int) error {
	args := argumentos(plataformaID, actor, appID, secretoHash, graciaHoras)
	return bd.Ejecutar(ctx, r.db, "CALL sp_app_secreto_rotar(?, ?, ?, ?, ?, ?, ?)", args...)
}

// RevocarSecreto invalida un secreto de inmediato.
func (r *Repositorio) RevocarSecreto(ctx context.Context, plataformaID int64, actor auditoria.Actor, appID, secretoID int64) error {
	args := argumentos(plataformaID, actor, appID, secretoID)
	return bd.Ejecutar(ctx, r.db, "CALL sp_app_secreto_revocar(?, ?, ?, ?, ?, ?)", args...)
}

// Secretos lista los últimos secretos de una app, sin su valor.
func (r *Repositorio) Secretos(ctx context.Context, plataformaID, appID int64) ([]Secreto, error) {
	var lista []Secreto
	err := bd.Filas(ctx, r.db, "CALL sp_app_secreto_listar(?, ?)", []any{plataformaID, appID},
		func(filas *sql.Rows) error {
			var s Secreto
			if err := filas.Scan(&s.ID, &s.Creado, &s.Expira, &s.Situacion); err != nil {
				return err
			}
			lista = append(lista, s)
			return nil
		})
	return lista, err
}

// HabilitarTenant habilita la app para el tenant del código dado, o le quita la habilitación.
func (r *Repositorio) HabilitarTenant(ctx context.Context, plataformaID int64, actor auditoria.Actor, appID int64, codigo string, habilitar bool) error {
	args := argumentos(plataformaID, actor, appID, codigo, habilitar)
	return bd.Ejecutar(ctx, r.db, "CALL sp_app_tenant_habilitar(?, ?, ?, ?, ?, ?, ?)", args...)
}

// TenantsHabilitados lista los tenants que pueden usar la app.
func (r *Repositorio) TenantsHabilitados(ctx context.Context, plataformaID, appID int64) ([]TenantHabilitado, error) {
	var lista []TenantHabilitado
	err := bd.Filas(ctx, r.db, "CALL sp_app_tenant_listar(?, ?)", []any{plataformaID, appID},
		func(filas *sql.Rows) error {
			var t TenantHabilitado
			if err := filas.Scan(&t.ID, &t.Codigo, &t.Nombre, &t.Visible); err != nil {
				return err
			}
			lista = append(lista, t)
			return nil
		})
	return lista, err
}

// DeTenant lista las apps habilitadas para un tenant.
func (r *Repositorio) DeTenant(ctx context.Context, tenantID int64) ([]AppDeTenant, error) {
	var lista []AppDeTenant
	err := bd.Filas(ctx, r.db, "CALL sp_tenant_app_listar(?)", []any{tenantID},
		func(filas *sql.Rows) error {
			var a AppDeTenant
			if err := filas.Scan(&a.ID, &a.Nombre, &a.Descripcion, &a.Estado, &a.Visible, &a.Orden, &a.NombreVisible); err != nil {
				return err
			}
			lista = append(lista, a)
			return nil
		})
	return lista, err
}

// ActualizarDeTenant guarda cómo presenta el tenant una app en su baúl.
func (r *Repositorio) ActualizarDeTenant(ctx context.Context, tenantID int64, actor auditoria.Actor, a AppDeTenant) error {
	args := argumentos(tenantID, actor, a.ID, a.Visible, a.Orden, a.NombreVisible)
	return bd.Ejecutar(ctx, r.db, "CALL sp_tenant_app_actualizar(?, ?, ?, ?, ?, ?, ?, ?)", args...)
}

// OcultarSinAcceso indica si el baúl del tenant oculta las apps donde la persona no tiene acceso.
func (r *Repositorio) OcultarSinAcceso(ctx context.Context, tenantID int64) (bool, error) {
	var ocultar bool
	_, err := bd.UnaFila(ctx, r.db, "CALL sp_tenant_baul_obtener(?)", []any{tenantID}, &ocultar)
	return ocultar, err
}

// GuardarOcultarSinAcceso cambia esa preferencia del baúl.
func (r *Repositorio) GuardarOcultarSinAcceso(ctx context.Context, tenantID int64, actor auditoria.Actor, ocultar bool) error {
	return bd.Ejecutar(ctx, r.db, "CALL sp_tenant_baul_actualizar(?, ?, ?, ?, ?)", argumentos(tenantID, actor, ocultar)...)
}

// DeBaul lista las apps que el baúl del tenant muestra: habilitadas, visibles y activas.
func (r *Repositorio) DeBaul(ctx context.Context, tenantID int64) ([]AppDeBaul, error) {
	var lista []AppDeBaul
	err := bd.Filas(ctx, r.db, "CALL sp_baul_listar(?)", []any{tenantID},
		func(filas *sql.Rows) error {
			var a AppDeBaul
			if err := filas.Scan(&a.ID, &a.ClientID, &a.Nombre, &a.Descripcion, &a.URLInicio, &a.URLAcceso, &a.HuellaIcono); err != nil {
				return err
			}
			lista = append(lista, a)
			return nil
		})
	return lista, err
}
