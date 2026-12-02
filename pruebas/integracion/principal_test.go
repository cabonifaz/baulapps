// Package integracion prueba los stored procedures y las reglas de acceso contra
// un MySQL real. Usa la base indicada por DB_DSN / DB_DSN_MIGRACION, que debe
// terminar en "_test" porque se vacía por completo en cada corrida.
package integracion

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/go-sql-driver/mysql"
	"github.com/golang-migrate/migrate/v4"

	"github.com/cabonifaz/baulapps/db"
	"github.com/cabonifaz/baulapps/internal/bd"
	"github.com/cabonifaz/baulapps/internal/config"
)

const archivoEnvLocal = "../../.env.test"

var (
	bdApp       *sql.DB // usuario de la aplicación: solo EXECUTE
	bdMigracion *sql.DB // usuario de migraciones: prepara datos de prueba
)

func TestMain(m *testing.M) {
	os.Exit(correr(m))
}

func correr(m *testing.M) int {
	if _, err := os.Stat(archivoEnvLocal); err == nil {
		if err := config.CargarArchivo(archivoEnvLocal); err != nil {
			fmt.Fprintln(os.Stderr, "integración:", err)
			return 1
		}
	}
	dsnApp, dsnMigracion := os.Getenv("DB_DSN"), os.Getenv("DB_DSN_MIGRACION")
	if dsnApp == "" || dsnMigracion == "" {
		if os.Getenv("CI") != "" {
			fmt.Fprintln(os.Stderr, "integración: faltan DB_DSN y DB_DSN_MIGRACION en CI")
			return 1
		}
		fmt.Fprintln(os.Stderr, "integración omitida: define DB_DSN y DB_DSN_MIGRACION o crea .env.test")
		return 0
	}
	if err := preparar(dsnApp, dsnMigracion); err != nil {
		fmt.Fprintln(os.Stderr, "integración:", err)
		return 1
	}
	defer func() { _ = bdApp.Close(); _ = bdMigracion.Close() }()
	return m.Run()
}

func preparar(dsnApp, dsnMigracion string) error {
	for _, dsn := range []string{dsnApp, dsnMigracion} {
		cfg, err := mysql.ParseDSN(dsn)
		if err != nil {
			return errors.New("DSN de pruebas inválido")
		}
		if !strings.HasSuffix(cfg.DBName, "_test") {
			return fmt.Errorf("la base %q no termina en _test: no se usará para pruebas", cfg.DBName)
		}
	}
	var err error
	if bdMigracion, err = bd.AbrirMigracion(dsnMigracion); err != nil {
		return err
	}
	if bdApp, err = bd.Abrir(dsnApp); err != nil {
		return err
	}
	if err := vaciarBase(bdMigracion); err != nil {
		return fmt.Errorf("vaciar base de pruebas: %w", err)
	}
	if _, err := bd.Migrar(dsnMigracion, db.Migraciones); err != nil {
		return err
	}
	return nil
}

// vaciarBase elimina todas las tablas y rutinas de la base de pruebas.
func vaciarBase(conexion *sql.DB) error {
	ctx, cancelar := contexto()
	defer cancelar()
	objetos := []struct{ consulta, sentencia string }{
		{"SELECT routine_name FROM information_schema.routines WHERE routine_schema = DATABASE() AND routine_type = 'PROCEDURE'", "DROP PROCEDURE IF EXISTS "},
		{"SELECT table_name FROM information_schema.tables WHERE table_schema = DATABASE()", "DROP TABLE IF EXISTS "},
	}
	if _, err := conexion.ExecContext(ctx, "SET FOREIGN_KEY_CHECKS = 0"); err != nil {
		return err
	}
	for _, objeto := range objetos {
		nombres, err := listar(ctx, conexion, objeto.consulta)
		if err != nil {
			return err
		}
		for _, nombre := range nombres {
			sentencia := objeto.sentencia + "`" + strings.ReplaceAll(nombre, "`", "``") + "`"
			if _, err := conexion.ExecContext(ctx, sentencia); err != nil {
				return err
			}
		}
	}
	_, err := conexion.ExecContext(ctx, "SET FOREIGN_KEY_CHECKS = 1")
	return err
}

func listar(ctx context.Context, conexion *sql.DB, consulta string) ([]string, error) {
	filas, err := conexion.QueryContext(ctx, consulta)
	if err != nil {
		return nil, err
	}
	defer func() { _ = filas.Close() }()
	var nombres []string
	for filas.Next() {
		var nombre string
		if err := filas.Scan(&nombre); err != nil {
			return nil, err
		}
		nombres = append(nombres, nombre)
	}
	return nombres, filas.Err()
}

func contexto() (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.Background(), 60*time.Second)
}

// crearTenant inserta un tenant de prueba y lo elimina al terminar el test.
func crearTenant(t *testing.T, codigo, nombre, estado string) int64 {
	t.Helper()
	ctx, cancelar := contexto()
	defer cancelar()
	resultado, err := bdMigracion.ExecContext(ctx,
		"INSERT INTO tenants (codigo, nombre, estado) VALUES (?, ?, ?)", codigo, nombre, estado)
	if err != nil {
		t.Fatalf("crear tenant %s: %v", codigo, err)
	}
	id, err := resultado.LastInsertId()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		ctx, cancelar := contexto()
		defer cancelar()
		if _, err := bdMigracion.ExecContext(ctx, "DELETE FROM tenants WHERE id = ?", id); err != nil {
			t.Errorf("limpiar tenant %s: %v", codigo, err)
		}
	})
	return id
}

func TestMigracionesBajanYVuelvenASubir(t *testing.T) {
	migrador, err := bd.NuevoMigrador(bdMigracion, db.Migraciones)
	if err != nil {
		t.Fatal(err)
	}
	if err := migrador.Down(); err != nil {
		t.Fatalf("bajar migraciones: %v", err)
	}
	ctx, cancelar := contexto()
	defer cancelar()
	restantes, err := listar(ctx, bdMigracion,
		"SELECT table_name FROM information_schema.tables WHERE table_schema = DATABASE() AND table_name <> 'schema_migrations' "+
			"UNION ALL SELECT routine_name FROM information_schema.routines WHERE routine_schema = DATABASE()")
	if err != nil {
		t.Fatal(err)
	}
	if len(restantes) != 0 {
		t.Errorf("las migraciones down dejaron objetos: %v", restantes)
	}
	if err := migrador.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		t.Fatalf("volver a subir migraciones: %v", err)
	}
}
