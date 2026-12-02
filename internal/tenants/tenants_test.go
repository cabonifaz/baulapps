package tenants

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestCodigoValido(t *testing.T) {
	validos := []string{"a", "acme", "acme-peru", "a1", "0x"}
	invalidos := []string{"", "Acme", "-acme", "acme-", "ac me", "acme_peru", "a/b", "ñandu",
		"un-codigo-demasiado-largo-para-ser-valido"}
	for _, codigo := range validos {
		if !CodigoValido(codigo) {
			t.Errorf("%q debería ser válido", codigo)
		}
	}
	for _, codigo := range invalidos {
		if CodigoValido(codigo) {
			t.Errorf("%q debería ser inválido", codigo)
		}
	}
}

type origenFalso struct {
	llamadas int
	tenants  map[string]Tenant
	fallo    error
}

func (o *origenFalso) BuscarPorCodigo(_ context.Context, codigo string) (Tenant, error) {
	o.llamadas++
	if o.fallo != nil {
		return Tenant{}, o.fallo
	}
	if t, ok := o.tenants[codigo]; ok {
		return t, nil
	}
	return Tenant{}, ErrNoEncontrado
}

func nuevoDirectorioDePrueba(origen *origenFalso) (*Directorio, *time.Time) {
	reloj := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	d := NuevoDirectorio(origen, time.Minute)
	d.ahora = func() time.Time { return reloj }
	return d, &reloj
}

func TestDirectorioCacheaEncontradosYNoEncontrados(t *testing.T) {
	origen := &origenFalso{tenants: map[string]Tenant{"acme": {ID: 7, Codigo: "acme", Estado: EstadoActivo}}}
	d, _ := nuevoDirectorioDePrueba(origen)
	ctx := context.Background()

	for range 3 {
		tenant, err := d.BuscarPorCodigo(ctx, "acme")
		if err != nil || tenant.ID != 7 {
			t.Fatalf("acme: %+v, %v", tenant, err)
		}
		if _, err := d.BuscarPorCodigo(ctx, "otro"); !errors.Is(err, ErrNoEncontrado) {
			t.Fatalf("otro: se esperaba ErrNoEncontrado, se obtuvo %v", err)
		}
	}
	if origen.llamadas != 2 {
		t.Fatalf("llamadas al origen = %d, se esperaban 2", origen.llamadas)
	}
}

func TestDirectorioVuelveAConsultarAlCaducar(t *testing.T) {
	origen := &origenFalso{tenants: map[string]Tenant{"acme": {ID: 7, Codigo: "acme", Estado: EstadoActivo}}}
	d, reloj := nuevoDirectorioDePrueba(origen)
	ctx := context.Background()

	_, _ = d.BuscarPorCodigo(ctx, "acme")
	*reloj = reloj.Add(2 * time.Minute)
	origen.tenants["acme"] = Tenant{ID: 7, Codigo: "acme", Estado: EstadoSuspendido}

	tenant, err := d.BuscarPorCodigo(ctx, "acme")
	if err != nil || tenant.Activo() {
		t.Fatalf("se esperaba el tenant suspendido tras caducar: %+v, %v", tenant, err)
	}
}

func TestDirectorioNoCacheaFallosDelOrigen(t *testing.T) {
	origen := &origenFalso{fallo: errors.New("sin conexión")}
	d, _ := nuevoDirectorioDePrueba(origen)
	for range 2 {
		if _, err := d.BuscarPorCodigo(context.Background(), "acme"); err == nil {
			t.Fatal("se esperaba el error del origen")
		}
	}
	if origen.llamadas != 2 {
		t.Fatalf("un fallo no debe quedar en caché; llamadas = %d", origen.llamadas)
	}
}

func TestDirectorioNoConsultaCodigosInvalidos(t *testing.T) {
	origen := &origenFalso{}
	d, _ := nuevoDirectorioDePrueba(origen)
	if _, err := d.BuscarPorCodigo(context.Background(), "../etc"); !errors.Is(err, ErrNoEncontrado) {
		t.Fatalf("se esperaba ErrNoEncontrado, se obtuvo %v", err)
	}
	if origen.llamadas != 0 {
		t.Fatal("un código inválido no debe llegar a la base de datos")
	}
}
