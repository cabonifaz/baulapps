// Package auditoria identifica quién hace cada cambio y consulta la bitácora del tenant.
// El registro de cada cambio lo hacen los stored procedures dentro de su transacción.
package auditoria

import (
	"context"
	"database/sql"
	"time"

	"github.com/cabonifaz/baulapps/internal/bd"
)

// Actor es quien origina un cambio: se envía a todos los SP que modifican datos.
type Actor struct {
	UsuarioID int64 // 0 = sin usuario (procesos del sistema)
	IP        string
	Solicitud string
}

// Args devuelve los tres parámetros de actor en el orden que esperan los SP.
func (a Actor) Args() []any {
	return []any{sql.NullInt64{Int64: a.UsuarioID, Valid: a.UsuarioID > 0}, a.IP, a.Solicitud}
}

// Registro es una entrada de la bitácora.
type Registro struct {
	ID        int64
	Fecha     time.Time
	ActorID   int64
	Accion    string
	Entidad   string
	EntidadID string
	Detalle   string
	IP        string
}

// Repositorio consulta la bitácora mediante stored procedures.
type Repositorio struct {
	db *sql.DB
}

// NuevoRepositorio crea el repositorio sobre el pool de la aplicación.
func NuevoRepositorio(db *sql.DB) *Repositorio { return &Repositorio{db: db} }

// Listar devuelve una página de la bitácora del tenant y el total de registros.
func (r *Repositorio) Listar(ctx context.Context, tenantID int64, pagina, tamano int) ([]Registro, int, error) {
	var (
		registros []Registro
		total     int
	)
	err := bd.Filas(ctx, r.db, "CALL sp_auditoria_listar(?, ?, ?)", []any{tenantID, pagina, tamano},
		func(filas *sql.Rows) error {
			var reg Registro
			if err := filas.Scan(&reg.ID, &reg.Fecha, &reg.ActorID, &reg.Accion, &reg.Entidad,
				&reg.EntidadID, &reg.Detalle, &reg.IP, &total); err != nil {
				return err
			}
			registros = append(registros, reg)
			return nil
		})
	return registros, total, err
}
