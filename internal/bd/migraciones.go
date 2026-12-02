package bd

import (
	"database/sql"
	"errors"
	"fmt"
	"io/fs"

	"github.com/golang-migrate/migrate/v4"
	mysqlmigrate "github.com/golang-migrate/migrate/v4/database/mysql"
	"github.com/golang-migrate/migrate/v4/source/iofs"
)

const carpetaMigraciones = "migrations"

// NuevoMigrador prepara golang-migrate sobre una conexión de migración ya abierta.
func NuevoMigrador(db *sql.DB, fuente fs.FS) (*migrate.Migrate, error) {
	origen, err := iofs.New(fuente, carpetaMigraciones)
	if err != nil {
		return nil, fmt.Errorf("leer migraciones: %w", err)
	}
	destino, err := mysqlmigrate.WithInstance(db, &mysqlmigrate.Config{})
	if err != nil {
		return nil, fmt.Errorf("preparar destino de migraciones: %w", err)
	}
	migrador, err := migrate.NewWithInstance("iofs", origen, "mysql", destino)
	if err != nil {
		return nil, fmt.Errorf("crear migrador: %w", err)
	}
	return migrador, nil
}

// Migrar aplica todas las migraciones pendientes y devuelve la versión resultante.
func Migrar(dsn string, fuente fs.FS) (uint, error) {
	db, err := AbrirMigracion(dsn)
	if err != nil {
		return 0, err
	}
	defer func() { _ = db.Close() }()

	migrador, err := NuevoMigrador(db, fuente)
	if err != nil {
		return 0, err
	}
	if err := migrador.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		return 0, fmt.Errorf("aplicar migraciones: %w", err)
	}
	version, sucia, err := migrador.Version()
	if err != nil {
		return 0, fmt.Errorf("leer versión de migraciones: %w", err)
	}
	if sucia {
		return version, fmt.Errorf("la migración %d quedó a medias; requiere revisión manual", version)
	}
	return version, nil
}
