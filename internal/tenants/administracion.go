package tenants

import (
	"context"
	"database/sql"
	"time"

	"github.com/cabonifaz/baulapps/internal/auditoria"
	"github.com/cabonifaz/baulapps/internal/bd"
)

// Identidad son los datos legales y de presentación de un tenant.
type Identidad struct {
	ID          int64
	Codigo      string
	Nombre      string
	RazonSocial string
	RUC         string
	Estado      string
}

// Resumen es una fila del listado de tenants de la plataforma.
type Resumen struct {
	Identidad
	Creado time.Time
}

// Activo indica si el tenant listado puede operar.
func (r Resumen) Activo() bool { return r.Estado == EstadoActivo }

// Crear da de alta un tenant con su configuración por defecto. `plataformaID` es el
// tenant del super administrador que lo crea; el SP rechaza cualquier otro.
func (r *Repositorio) Crear(ctx context.Context, plataformaID int64, actor auditoria.Actor, nuevo Identidad) (int64, error) {
	args := append([]any{plataformaID}, actor.Args()...)
	args = append(args, nuevo.Codigo, nuevo.Nombre, nuevo.RazonSocial, nuevo.RUC)
	return bd.EjecutarConID(ctx, r.db, "CALL sp_tenant_crear(?, ?, ?, ?, ?, ?, ?, ?, @p_id)", args...)
}

// Listar devuelve una página de tenants y el total. Solo para el tenant de plataforma.
func (r *Repositorio) Listar(ctx context.Context, plataformaID int64, busqueda string, pagina, tamano int) ([]Resumen, int, error) {
	var (
		lista []Resumen
		total int
	)
	err := bd.Filas(ctx, r.db, "CALL sp_tenant_listar(?, ?, ?, ?)", []any{plataformaID, busqueda, pagina, tamano},
		func(filas *sql.Rows) error {
			var t Resumen
			if err := filas.Scan(&t.ID, &t.Codigo, &t.Nombre, &t.RazonSocial, &t.RUC, &t.Estado, &t.Creado, &total); err != nil {
				return err
			}
			lista = append(lista, t)
			return nil
		})
	return lista, total, err
}

// CambiarEstado suspende o reactiva un tenant. Solo para el tenant de plataforma.
func (r *Repositorio) CambiarEstado(ctx context.Context, plataformaID int64, actor auditoria.Actor, objetivoID int64, estado string) error {
	args := append([]any{plataformaID}, actor.Args()...)
	args = append(args, objetivoID, estado)
	return bd.Ejecutar(ctx, r.db, "CALL sp_tenant_cambiar_estado(?, ?, ?, ?, ?, ?)", args...)
}

// Identidad devuelve los datos del tenant.
func (r *Repositorio) Identidad(ctx context.Context, tenantID int64) (Identidad, error) {
	var i Identidad
	hubo, err := bd.UnaFila(ctx, r.db, "CALL sp_tenant_identidad_obtener(?)", []any{tenantID},
		&i.ID, &i.Codigo, &i.Nombre, &i.RazonSocial, &i.RUC, &i.Estado)
	if err == nil && !hubo {
		err = ErrNoEncontrado
	}
	return i, err
}

// ActualizarIdentidad cambia nombre, razón social y RUC del tenant.
func (r *Repositorio) ActualizarIdentidad(ctx context.Context, tenantID int64, actor auditoria.Actor, datos Identidad) error {
	args := append([]any{tenantID}, actor.Args()...)
	args = append(args, datos.Nombre, datos.RazonSocial, datos.RUC)
	return bd.Ejecutar(ctx, r.db, "CALL sp_tenant_identidad_actualizar(?, ?, ?, ?, ?, ?, ?)", args...)
}
