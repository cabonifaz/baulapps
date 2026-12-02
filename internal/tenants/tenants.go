// Package tenants resuelve y administra los tenants de la plataforma.
package tenants

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"regexp"
)

// Estados posibles de un tenant.
const (
	EstadoActivo     = "activo"
	EstadoSuspendido = "suspendido"
)

// ErrNoEncontrado indica que no existe un tenant con el código pedido.
var ErrNoEncontrado = errors.New("tenant no encontrado")

var patronCodigo = regexp.MustCompile(`^[a-z0-9](?:[a-z0-9-]{0,30}[a-z0-9])?$`)

// Tenant es la identidad mínima que viaja en cada solicitud.
type Tenant struct {
	ID     int64
	Codigo string
	Nombre string
	Estado string
}

// Activo indica si el tenant puede operar.
func (t Tenant) Activo() bool { return t.Estado == EstadoActivo }

// CodigoValido verifica el formato del código público de un tenant.
func CodigoValido(codigo string) bool { return patronCodigo.MatchString(codigo) }

// Repositorio llama a los stored procedures de tenants.
type Repositorio struct {
	db *sql.DB
}

// NuevoRepositorio crea el repositorio sobre el pool de la aplicación.
func NuevoRepositorio(db *sql.DB) *Repositorio { return &Repositorio{db: db} }

// BuscarPorCodigo devuelve el tenant con ese código o ErrNoEncontrado.
func (r *Repositorio) BuscarPorCodigo(ctx context.Context, codigo string) (Tenant, error) {
	if !CodigoValido(codigo) {
		return Tenant{}, ErrNoEncontrado
	}
	filas, err := r.db.QueryContext(ctx, "CALL sp_tenant_resolver(?)", codigo)
	if err != nil {
		return Tenant{}, fmt.Errorf("sp_tenant_resolver: %w", err)
	}
	defer func() { _ = filas.Close() }()

	if !filas.Next() {
		if err := filas.Err(); err != nil {
			return Tenant{}, fmt.Errorf("sp_tenant_resolver: %w", err)
		}
		return Tenant{}, ErrNoEncontrado
	}
	var t Tenant
	if err := filas.Scan(&t.ID, &t.Codigo, &t.Nombre, &t.Estado); err != nil {
		return Tenant{}, fmt.Errorf("sp_tenant_resolver: %w", err)
	}
	return t, filas.Err()
}
