package bd

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/go-sql-driver/mysql"
)

const (
	numeroSignal = 1644
	estadoSignal = "45000"
)

// ErrorNegocio es un rechazo de un stored procedure (SIGNAL SQLSTATE '45000').
// Codigo es estable y se traduce a un mensaje para el usuario en la capa web.
type ErrorNegocio struct {
	Codigo string
}

func (e *ErrorNegocio) Error() string { return "regla de negocio: " + e.Codigo }

// NuevoErrorNegocio crea un rechazo de negocio detectado en la aplicación
// (validaciones que MySQL no puede hacer, como el contraste de colores).
func NuevoErrorNegocio(codigo string) error { return &ErrorNegocio{Codigo: codigo} }

// CodigoNegocio devuelve el código si el error es un rechazo de negocio.
func CodigoNegocio(err error) (string, bool) {
	var negocio *ErrorNegocio
	if errors.As(err, &negocio) {
		return negocio.Codigo, true
	}
	return "", false
}

// envolver distingue los rechazos de negocio de las fallas técnicas.
func envolver(llamada string, err error) error {
	var errMySQL *mysql.MySQLError
	if errors.As(err, &errMySQL) && errMySQL.Number == numeroSignal && string(errMySQL.SQLState[:]) == estadoSignal {
		return &ErrorNegocio{Codigo: errMySQL.Message}
	}
	return fmt.Errorf("%s: %w", llamada, err)
}

// Ejecutar llama a un SP que no devuelve filas.
func Ejecutar(ctx context.Context, db *sql.DB, llamada string, args ...any) error {
	if _, err := db.ExecContext(ctx, llamada, args...); err != nil {
		return envolver(llamada, err)
	}
	return nil
}

// EjecutarConID llama a un SP cuyo último parámetro es `OUT p_id` (escrito como @p_id
// en la llamada) y devuelve su valor. Usa una sola conexión para el CALL y el SELECT.
func EjecutarConID(ctx context.Context, db *sql.DB, llamada string, args ...any) (int64, error) {
	conexion, err := db.Conn(ctx)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", llamada, err)
	}
	defer func() { _ = conexion.Close() }()

	if _, err := conexion.ExecContext(ctx, llamada, args...); err != nil {
		return 0, envolver(llamada, err)
	}
	var id int64
	if err := conexion.QueryRowContext(ctx, "SELECT @p_id").Scan(&id); err != nil {
		return 0, fmt.Errorf("%s: leer p_id: %w", llamada, err)
	}
	return id, nil
}

// UnaFila llama a un SP que devuelve cero o una fila. Indica si hubo fila.
func UnaFila(ctx context.Context, db *sql.DB, llamada string, args []any, destinos ...any) (bool, error) {
	hubo := false
	err := Filas(ctx, db, llamada, args, func(filas *sql.Rows) error {
		hubo = true
		return filas.Scan(destinos...)
	})
	return hubo, err
}

// Filas llama a un SP y entrega cada fila del primer conjunto de resultados a `leer`.
func Filas(ctx context.Context, db *sql.DB, llamada string, args []any, leer func(*sql.Rows) error) error {
	filas, err := db.QueryContext(ctx, llamada, args...)
	if err != nil {
		return envolver(llamada, err)
	}
	defer func() { _ = filas.Close() }()

	for filas.Next() {
		if err := leer(filas); err != nil {
			return fmt.Errorf("%s: %w", llamada, err)
		}
	}
	if err := filas.Err(); err != nil {
		return envolver(llamada, err)
	}
	return nil
}
