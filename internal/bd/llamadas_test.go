package bd

import (
	"errors"
	"fmt"
	"testing"

	"github.com/go-sql-driver/mysql"
)

func TestEnvolverDistingueNegocioDeFallasTecnicas(t *testing.T) {
	signal := &mysql.MySQLError{Number: 1644, SQLState: [5]byte{'4', '5', '0', '0', '0'}, Message: "TENANT_RUC_INVALIDO"}
	if codigo, ok := CodigoNegocio(envolver("CALL sp_x()", signal)); !ok || codigo != "TENANT_RUC_INVALIDO" {
		t.Fatalf("un SIGNAL 45000 es un rechazo de negocio: %q, %v", codigo, ok)
	}
	if codigo, ok := CodigoNegocio(fmt.Errorf("contexto: %w", envolver("CALL sp_x()", signal))); !ok || codigo != "TENANT_RUC_INVALIDO" {
		t.Fatal("el rechazo debe reconocerse aunque esté envuelto")
	}

	tecnicos := []error{
		&mysql.MySQLError{Number: 1045, SQLState: [5]byte{'2', '8', '0', '0', '0'}, Message: "Access denied"},
		&mysql.MySQLError{Number: 1644, SQLState: [5]byte{'H', 'Y', '0', '0', '0'}, Message: "otro estado"},
		errors.New("conexión perdida"),
	}
	for _, tecnico := range tecnicos {
		if _, ok := CodigoNegocio(envolver("CALL sp_x()", tecnico)); ok {
			t.Errorf("%v no es un rechazo de negocio", tecnico)
		}
	}
	if _, ok := CodigoNegocio(nil); ok {
		t.Error("nil no es un rechazo de negocio")
	}
}
