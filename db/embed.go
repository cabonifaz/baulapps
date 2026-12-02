// Package db incrusta las migraciones versionadas (tablas y stored procedures).
package db

import "embed"

// Migraciones contiene los archivos de /db/migrations.
//
//go:embed migrations/*.sql
var Migraciones embed.FS
