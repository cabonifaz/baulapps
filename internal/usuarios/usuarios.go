// Package usuarios administra las personas de cada tenant.
package usuarios

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/cabonifaz/baulapps/internal/auditoria"
	"github.com/cabonifaz/baulapps/internal/bd"
)

// Estados de un usuario.
const (
	EstadoActivo   = "activo"
	EstadoInactivo = "inactivo"
)

// ErrNoEncontrado indica que el usuario no existe en ese tenant.
var ErrNoEncontrado = errors.New("usuario no encontrado")

// Usuario es una persona de un tenant. Campos guarda los valores de los campos
// personalizados por clave.
type Usuario struct {
	ID         int64
	Correo     string
	Nombre     string
	Rol        string
	Estado     string
	Bloqueado  bool
	TieneClave bool
	MFAActivo  bool
	Campos     map[string]string
}

// Activo indica si el usuario puede ingresar.
func (u Usuario) Activo() bool { return u.Estado == EstadoActivo }

// Repositorio llama a los SP de usuarios.
type Repositorio struct {
	db *sql.DB
}

// NuevoRepositorio crea el repositorio sobre el pool de la aplicación.
func NuevoRepositorio(db *sql.DB) *Repositorio { return &Repositorio{db: db} }

func camposJSON(campos map[string]string) (string, error) {
	if campos == nil {
		campos = map[string]string{}
	}
	crudo, err := json.Marshal(campos)
	if err != nil {
		return "", fmt.Errorf("codificar campos: %w", err)
	}
	return string(crudo), nil
}

// Crear da de alta un usuario sin contraseña y devuelve su identificador.
func (r *Repositorio) Crear(ctx context.Context, tenantID int64, actor auditoria.Actor, u Usuario) (int64, error) {
	campos, err := camposJSON(u.Campos)
	if err != nil {
		return 0, err
	}
	args := append([]any{tenantID}, actor.Args()...)
	args = append(args, u.Correo, u.Nombre, u.Rol, campos)
	return bd.EjecutarConID(ctx, r.db, "CALL sp_usuario_crear(?, ?, ?, ?, ?, ?, ?, ?, @p_id)", args...)
}

// Actualizar guarda nombre, rol, estado y campos personalizados.
func (r *Repositorio) Actualizar(ctx context.Context, tenantID int64, actor auditoria.Actor, u Usuario) error {
	campos, err := camposJSON(u.Campos)
	if err != nil {
		return err
	}
	args := append([]any{tenantID}, actor.Args()...)
	args = append(args, u.ID, u.Nombre, u.Rol, u.Estado, campos)
	return bd.Ejecutar(ctx, r.db, "CALL sp_usuario_actualizar(?, ?, ?, ?, ?, ?, ?, ?, ?)", args...)
}

// Listar devuelve una página de usuarios del tenant y el total.
func (r *Repositorio) Listar(ctx context.Context, tenantID int64, busqueda string, pagina, tamano int) ([]Usuario, int, error) {
	var (
		lista []Usuario
		total int
	)
	err := bd.Filas(ctx, r.db, "CALL sp_usuario_listar(?, ?, ?, ?)", []any{tenantID, busqueda, pagina, tamano},
		func(filas *sql.Rows) error {
			var u Usuario
			if err := filas.Scan(&u.ID, &u.Correo, &u.Nombre, &u.Rol, &u.Estado, &u.Bloqueado,
				&u.TieneClave, &u.MFAActivo, &total); err != nil {
				return err
			}
			lista = append(lista, u)
			return nil
		})
	return lista, total, err
}

// Obtener devuelve un usuario del tenant con sus campos personalizados.
func (r *Repositorio) Obtener(ctx context.Context, tenantID, id int64) (Usuario, error) {
	var (
		u      Usuario
		campos string
	)
	hubo, err := bd.UnaFila(ctx, r.db, "CALL sp_usuario_obtener(?, ?)", []any{tenantID, id},
		&u.ID, &u.Correo, &u.Nombre, &u.Rol, &u.Estado, &u.Bloqueado, &u.TieneClave, &u.MFAActivo, &campos)
	if err != nil {
		return Usuario{}, err
	}
	if !hubo {
		return Usuario{}, ErrNoEncontrado
	}
	if err := json.Unmarshal([]byte(campos), &u.Campos); err != nil {
		return Usuario{}, fmt.Errorf("leer campos del usuario: %w", err)
	}
	return u, nil
}

// CrearAdministradorDeTenant es la operación de plataforma con la que el super
// administrador crea al primer administrador de otro tenant, con su código de acceso.
func (r *Repositorio) CrearAdministradorDeTenant(ctx context.Context, tenantPlataforma int64, actor auditoria.Actor,
	tenantDestino int64, correo, nombre, codigoHash string, minutos int) (int64, error) {
	args := append([]any{tenantPlataforma}, actor.Args()...)
	args = append(args, tenantDestino, correo, nombre, codigoHash, minutos)
	return bd.EjecutarConID(ctx, r.db, "CALL sp_tenant_administrador_crear(?, ?, ?, ?, ?, ?, ?, ?, ?, @p_id)", args...)
}

// PrepararSuperAdmin crea el primer super administrador (o le renueva el código de
// acceso). Solo lo usa el comando `baul crear-superadmin`.
func (r *Repositorio) PrepararSuperAdmin(ctx context.Context, tenantPlataforma int64, correo, nombre, codigoHash string, minutos int) (int64, error) {
	return bd.EjecutarConID(ctx, r.db, "CALL sp_plataforma_super_admin_preparar(?, ?, ?, ?, ?, @p_id)",
		tenantPlataforma, correo, nombre, codigoHash, minutos)
}
