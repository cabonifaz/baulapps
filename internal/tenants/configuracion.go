package tenants

import (
	"context"
	"time"
	_ "time/tzdata" // La imagen distroless no siempre trae la base de zonas horarias.

	"github.com/cabonifaz/baulapps/internal/auditoria"
	"github.com/cabonifaz/baulapps/internal/bd"
)

// Preferencias regionales del tenant.
type Preferencias struct {
	ZonaHoraria string
	Idioma      string
}

// Seguridad es la política de acceso del tenant.
type Seguridad struct {
	MFAObligatorio         bool
	SesionMinutos          int
	ClaveLongitudMinima    int
	ClaveRequiereMayuscula bool
	ClaveRequiereNumero    bool
	ClaveRequiereSimbolo   bool
	MaxIntentos            int
	BloqueoMinutos         int
}

// Preferencias devuelve la zona horaria y el idioma del tenant.
func (r *Repositorio) Preferencias(ctx context.Context, tenantID int64) (Preferencias, error) {
	var p Preferencias
	hubo, err := bd.UnaFila(ctx, r.db, "CALL sp_tenant_preferencias_obtener(?)", []any{tenantID},
		&p.ZonaHoraria, &p.Idioma)
	if err == nil && !hubo {
		err = ErrNoEncontrado
	}
	return p, err
}

// ActualizarPreferencias guarda zona horaria e idioma. La existencia de la zona horaria
// se valida aquí porque MySQL no garantiza tener cargada la base de zonas.
func (r *Repositorio) ActualizarPreferencias(ctx context.Context, tenantID int64, actor auditoria.Actor, p Preferencias) error {
	if !zonaHorariaValida(p.ZonaHoraria) {
		return bd.NuevoErrorNegocio("PREFERENCIAS_ZONA_INVALIDA")
	}
	args := append([]any{tenantID}, actor.Args()...)
	args = append(args, p.ZonaHoraria, p.Idioma)
	return bd.Ejecutar(ctx, r.db, "CALL sp_tenant_preferencias_actualizar(?, ?, ?, ?, ?, ?)", args...)
}

func zonaHorariaValida(nombre string) bool {
	if nombre == "" || nombre == "Local" {
		return false
	}
	_, err := time.LoadLocation(nombre)
	return err == nil
}

// Seguridad devuelve la política de acceso del tenant.
func (r *Repositorio) Seguridad(ctx context.Context, tenantID int64) (Seguridad, error) {
	var s Seguridad
	hubo, err := bd.UnaFila(ctx, r.db, "CALL sp_tenant_seguridad_obtener(?)", []any{tenantID},
		&s.MFAObligatorio, &s.SesionMinutos, &s.ClaveLongitudMinima, &s.ClaveRequiereMayuscula,
		&s.ClaveRequiereNumero, &s.ClaveRequiereSimbolo, &s.MaxIntentos, &s.BloqueoMinutos)
	if err == nil && !hubo {
		err = ErrNoEncontrado
	}
	return s, err
}

// ActualizarSeguridad guarda la política de acceso; el SP valida los rangos.
func (r *Repositorio) ActualizarSeguridad(ctx context.Context, tenantID int64, actor auditoria.Actor, s Seguridad) error {
	args := append([]any{tenantID}, actor.Args()...)
	args = append(args, s.MFAObligatorio, s.SesionMinutos, s.ClaveLongitudMinima, s.ClaveRequiereMayuscula,
		s.ClaveRequiereNumero, s.ClaveRequiereSimbolo, s.MaxIntentos, s.BloqueoMinutos)
	return bd.Ejecutar(ctx, r.db, "CALL sp_tenant_seguridad_actualizar(?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)", args...)
}
