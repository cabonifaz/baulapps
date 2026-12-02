package tenants

import (
	"context"
	"errors"
	"sync"
	"time"
)

const maxEntradasDirectorio = 2048

// Buscador obtiene un tenant por su código.
type Buscador interface {
	BuscarPorCodigo(ctx context.Context, codigo string) (Tenant, error)
}

// Directorio guarda en memoria, por poco tiempo, el resultado de resolver tenants
// para no ir a MySQL en cada solicitud. También recuerda los códigos inexistentes.
type Directorio struct {
	origen   Buscador
	vigencia time.Duration
	ahora    func() time.Time

	mu       sync.Mutex
	entradas map[string]entrada
}

type entrada struct {
	tenant Tenant
	existe bool
	caduca time.Time
}

// NuevoDirectorio envuelve un Buscador con una caché de la vigencia indicada.
func NuevoDirectorio(origen Buscador, vigencia time.Duration) *Directorio {
	return &Directorio{
		origen:   origen,
		vigencia: vigencia,
		ahora:    time.Now,
		entradas: make(map[string]entrada),
	}
}

// BuscarPorCodigo responde desde la caché o consulta al origen.
func (d *Directorio) BuscarPorCodigo(ctx context.Context, codigo string) (Tenant, error) {
	if !CodigoValido(codigo) {
		return Tenant{}, ErrNoEncontrado
	}
	if e, ok := d.leer(codigo); ok {
		if !e.existe {
			return Tenant{}, ErrNoEncontrado
		}
		return e.tenant, nil
	}

	tenant, err := d.origen.BuscarPorCodigo(ctx, codigo)
	switch {
	case err == nil:
		d.guardar(codigo, entrada{tenant: tenant, existe: true})
	case errors.Is(err, ErrNoEncontrado):
		d.guardar(codigo, entrada{})
	}
	return tenant, err
}

func (d *Directorio) leer(codigo string) (entrada, bool) {
	d.mu.Lock()
	defer d.mu.Unlock()
	e, ok := d.entradas[codigo]
	if !ok || d.ahora().After(e.caduca) {
		return entrada{}, false
	}
	return e, true
}

func (d *Directorio) guardar(codigo string, e entrada) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if len(d.entradas) >= maxEntradasDirectorio {
		clear(d.entradas)
	}
	e.caduca = d.ahora().Add(d.vigencia)
	d.entradas[codigo] = e
}

// Olvidar vacía la caché; se llama cuando cambia el nombre o el estado de un tenant.
func (d *Directorio) Olvidar() {
	d.mu.Lock()
	defer d.mu.Unlock()
	clear(d.entradas)
}
