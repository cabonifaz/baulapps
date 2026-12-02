package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/cabonifaz/baulapps/internal/acceso"
	"github.com/cabonifaz/baulapps/internal/bd"
	"github.com/cabonifaz/baulapps/internal/config"
	"github.com/cabonifaz/baulapps/internal/tenants"
	"github.com/cabonifaz/baulapps/internal/usuarios"
)

const esperaSuperAdmin = 30 * time.Second

// crearSuperAdmin prepara al primer super administrador de la plataforma e imprime, una
// única vez, el código de acceso con el que definirá su contraseña. Si ese correo ya es
// super administrador, solo le renueva el código (recuperación de emergencia).
func crearSuperAdmin(cfg config.Config) error {
	correo := strings.TrimSpace(os.Getenv("BAUL_ADMIN_CORREO"))
	nombre := strings.TrimSpace(os.Getenv("BAUL_ADMIN_NOMBRE"))
	if correo == "" || nombre == "" {
		return errors.New("define BAUL_ADMIN_CORREO y BAUL_ADMIN_NOMBRE")
	}
	conexion, err := bd.Abrir(cfg.DSN)
	if err != nil {
		return err
	}
	defer func() { _ = conexion.Close() }()

	ctx, cancelar := context.WithTimeout(context.Background(), esperaSuperAdmin)
	defer cancelar()
	codigo, codigoHash := acceso.NuevoCodigo()
	_, err = usuarios.NuevoRepositorio(conexion).PrepararSuperAdmin(ctx, tenants.IDPlataforma, correo, nombre,
		codigoHash, acceso.MinutosCodigo)
	if negocio, esNegocio := bd.CodigoNegocio(err); esNegocio {
		return fmt.Errorf("no se pudo preparar el super administrador: %s", negocio)
	}
	if err != nil {
		return err
	}
	// El código va a la salida estándar del operador, no al log estructurado.
	fmt.Printf("Super administrador listo: %s\nCódigo de acceso (vale %d horas, un solo uso): %s\n"+
		"Define la contraseña en /t/%s/recuperar\n", correo, acceso.MinutosCodigo/60, codigo, tenants.CodigoPlataforma)
	return nil
}
