package bd

import (
	"strings"
	"testing"
)

func TestAbrirRechazaDSNVacio(t *testing.T) {
	if _, err := Abrir(""); err == nil {
		t.Fatal("se esperaba error con DSN vacío")
	}
}

func TestAbrirNoFiltraLaContrasenaEnElError(t *testing.T) {
	_, err := Abrir("usuario:secreto-super@tcp(host:3306/sin-cerrar")
	if err == nil {
		t.Fatal("se esperaba error con DSN mal formado")
	}
	if strings.Contains(err.Error(), "secreto-super") {
		t.Fatalf("el error expone la contraseña: %v", err)
	}
}

func TestAbrirLimitaElPool(t *testing.T) {
	db, err := Abrir("usuario:clave@tcp(127.0.0.1:1)/base")
	if err != nil {
		t.Fatalf("Abrir: %v", err)
	}
	defer func() { _ = db.Close() }()
	if maximo := db.Stats().MaxOpenConnections; maximo != 10 {
		t.Fatalf("máximo de conexiones = %d, se esperaba 10", maximo)
	}
}
