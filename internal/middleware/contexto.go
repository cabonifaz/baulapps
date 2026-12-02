// Package middleware contiene los filtros HTTP comunes: registro, cabeceras de
// seguridad, límite de solicitudes y resolución del tenant.
package middleware

import (
	"context"
	"net/http"

	"github.com/cabonifaz/baulapps/internal/tenants"
)

type claveContexto int

const (
	claveSolicitud claveContexto = iota
	claveAlcance
)

// Solicitud guarda los datos de la petición que usan los logs y la auditoría.
type Solicitud struct {
	ID       string
	IP       string
	TenantID int64
}

// AlcanceTenant es el tenant resuelto para la solicitud y el prefijo de sus rutas
// ("" con subdominio, "/t/{codigo}" con ruta).
type AlcanceTenant struct {
	Tenant  tenants.Tenant
	Prefijo string
}

// PaginasError dibuja las páginas de error genéricas.
type PaginasError interface {
	Error(w http.ResponseWriter, r *http.Request, estado int)
}

// SolicitudDe devuelve los datos de la solicitud en curso.
func SolicitudDe(ctx context.Context) *Solicitud {
	if s, ok := ctx.Value(claveSolicitud).(*Solicitud); ok {
		return s
	}
	return &Solicitud{}
}

// AlcanceDe devuelve el tenant resuelto por el middleware, si lo hay.
func AlcanceDe(ctx context.Context) (AlcanceTenant, bool) {
	a, ok := ctx.Value(claveAlcance).(AlcanceTenant)
	return a, ok
}
