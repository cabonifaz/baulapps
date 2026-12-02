// Package bd abre las conexiones a MySQL y aplica las migraciones.
// Go nunca ejecuta SQL de negocio: solo llama stored procedures.
package bd

import (
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/go-sql-driver/mysql"
)

const (
	maxConexiones       = 10
	maxConexionesOcio   = 5
	vidaMaximaConexion  = 5 * time.Minute
	ocioMaximoConexion  = 45 * time.Second // menor al wait_timeout del servidor (60 s)
	zonaHorariaDeSesion = "'+00:00'"
)

// Abrir crea el pool de la aplicación (usuario con solo EXECUTE).
func Abrir(dsn string) (*sql.DB, error) {
	return abrir(dsn, false, maxConexiones)
}

// AbrirMigracion crea una conexión para migraciones (usuario con DDL).
// Es la única que permite varias sentencias por archivo.
func AbrirMigracion(dsn string) (*sql.DB, error) {
	return abrir(dsn, true, 2)
}

func abrir(dsn string, multiSentencia bool, conexiones int) (*sql.DB, error) {
	if dsn == "" {
		return nil, errors.New("DSN de base de datos vacío")
	}
	cfg, err := mysql.ParseDSN(dsn)
	if err != nil {
		// El error del driver puede incluir el DSN con la contraseña: no se propaga.
		return nil, errors.New("DSN de base de datos inválido")
	}
	cfg.ParseTime = true
	cfg.Loc = time.UTC
	cfg.MultiStatements = multiSentencia
	cfg.InterpolateParams = false
	cfg.Timeout = 10 * time.Second
	cfg.ReadTimeout = 30 * time.Second
	cfg.WriteTimeout = 30 * time.Second
	if cfg.Params == nil {
		cfg.Params = map[string]string{}
	}
	cfg.Params["time_zone"] = zonaHorariaDeSesion

	conector, err := mysql.NewConnector(cfg)
	if err != nil {
		return nil, fmt.Errorf("preparar conexión MySQL: %w", err)
	}
	db := sql.OpenDB(conector)
	db.SetMaxOpenConns(conexiones)
	db.SetMaxIdleConns(min(conexiones, maxConexionesOcio))
	db.SetConnMaxLifetime(vidaMaximaConexion)
	db.SetConnMaxIdleTime(ocioMaximoConexion)
	return db, nil
}
