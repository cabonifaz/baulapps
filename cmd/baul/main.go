// Comando baul: monolito de la intranet Baúl.
//
//	baul servir    inicia el servidor HTTP
//	baul migrar    aplica las migraciones pendientes
//	baul arrancar  aplica las migraciones y luego inicia el servidor (usado en Docker)
//	baul crear-superadmin  crea el primer super administrador y muestra su código de acceso
package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/cabonifaz/baulapps/db"
	"github.com/cabonifaz/baulapps/internal/bd"
	"github.com/cabonifaz/baulapps/internal/config"
	"github.com/cabonifaz/baulapps/internal/servidor"
)

const esperaConexionInicial = 20 * time.Second

func main() {
	if err := ejecutar(os.Args[1:]); err != nil {
		slog.Error("el proceso terminó con error", slog.Any("error", err))
		os.Exit(1)
	}
}

func ejecutar(argumentos []string) error {
	if len(argumentos) != 1 {
		return errors.New("uso: baul servir | migrar | arrancar | crear-superadmin")
	}
	cfg, err := config.Cargar()
	if err != nil {
		return err
	}
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: cfg.NivelLog}))
	slog.SetDefault(logger)

	switch argumentos[0] {
	case "servir":
		return servir(cfg, logger)
	case "migrar":
		return migrar(cfg, logger)
	case "arrancar":
		if err := migrar(cfg, logger); err != nil {
			return err
		}
		return servir(cfg, logger)
	case "crear-superadmin":
		return crearSuperAdmin(cfg)
	}
	return fmt.Errorf("comando desconocido: %q", argumentos[0])
}

func migrar(cfg config.Config, logger *slog.Logger) error {
	version, err := bd.Migrar(cfg.DSNMigracion, db.Migraciones)
	if err != nil {
		return err
	}
	logger.Info("migraciones al día", slog.Uint64("version", uint64(version)))
	return nil
}

// verificarConexion falla rápido si MySQL no responde y deja el pool caliente.
func verificarConexion(conexion *sql.DB) error {
	ctx, cancelar := context.WithTimeout(context.Background(), esperaConexionInicial)
	defer cancelar()
	if err := conexion.PingContext(ctx); err != nil {
		return fmt.Errorf("conectar a MySQL: %w", err)
	}
	return nil
}

func servir(cfg config.Config, logger *slog.Logger) error {
	conexion, err := bd.Abrir(cfg.DSN)
	if err != nil {
		return err
	}
	defer func() { _ = conexion.Close() }()
	if err := verificarConexion(conexion); err != nil {
		return err
	}

	srv, err := servidor.Nuevo(cfg, conexion, logger)
	if err != nil {
		return err
	}
	ctx, detener := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer detener()
	return srv.Ejecutar(ctx)
}
