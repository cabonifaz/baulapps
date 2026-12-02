package tenants

import (
	"context"
	"database/sql"
	"encoding/json"
	"strings"

	"github.com/cabonifaz/baulapps/internal/auditoria"
	"github.com/cabonifaz/baulapps/internal/bd"
)

// TipoLista es el tipo de campo personalizado que exige opciones.
const TipoLista = "lista"

const largoMaximoOpcion = 80

// Campo es un dato adicional que el tenant pide para sus usuarios.
type Campo struct {
	ID          int64
	Clave       string
	Etiqueta    string
	Tipo        string
	Opciones    []string
	Obligatorio bool
	Orden       int
	Activo      bool
}

// OpcionesTexto devuelve las opciones una por línea, como se editan en pantalla.
func (c Campo) OpcionesTexto() string { return strings.Join(c.Opciones, "\n") }

// OpcionesDesdeTexto convierte el texto de pantalla (una opción por línea) en la lista limpia.
func OpcionesDesdeTexto(texto string) []string {
	var opciones []string
	for _, linea := range strings.Split(texto, "\n") {
		if opcion := strings.TrimSpace(linea); opcion != "" {
			opciones = append(opciones, opcion)
		}
	}
	return opciones
}

// Campos devuelve los campos personalizados del tenant en su orden de presentación.
func (r *Repositorio) Campos(ctx context.Context, tenantID int64) ([]Campo, error) {
	var campos []Campo
	err := bd.Filas(ctx, r.db, "CALL sp_campo_personalizado_listar(?)", []any{tenantID},
		func(filas *sql.Rows) error {
			var (
				c        Campo
				opciones string
			)
			if err := filas.Scan(&c.ID, &c.Clave, &c.Etiqueta, &c.Tipo, &opciones, &c.Obligatorio, &c.Orden, &c.Activo); err != nil {
				return err
			}
			if err := json.Unmarshal([]byte(opciones), &c.Opciones); err != nil {
				return err
			}
			campos = append(campos, c)
			return nil
		})
	return campos, err
}

// CrearCampo agrega un campo personalizado al tenant y devuelve su identificador.
func (r *Repositorio) CrearCampo(ctx context.Context, tenantID int64, actor auditoria.Actor, c Campo) (int64, error) {
	opciones, err := opcionesJSON(c.Opciones)
	if err != nil {
		return 0, err
	}
	args := append([]any{tenantID}, actor.Args()...)
	args = append(args, c.Clave, c.Etiqueta, c.Tipo, opciones, c.Obligatorio, c.Orden)
	return bd.EjecutarConID(ctx, r.db,
		"CALL sp_campo_personalizado_crear(?, ?, ?, ?, ?, ?, ?, ?, ?, ?, @p_id)", args...)
}

// ActualizarCampo cambia etiqueta, opciones, obligatoriedad, orden y estado de un campo del tenant.
func (r *Repositorio) ActualizarCampo(ctx context.Context, tenantID int64, actor auditoria.Actor, c Campo) error {
	opciones, err := opcionesJSON(c.Opciones)
	if err != nil {
		return err
	}
	args := append([]any{tenantID}, actor.Args()...)
	args = append(args, c.ID, c.Etiqueta, opciones, c.Obligatorio, c.Orden, c.Activo)
	return bd.Ejecutar(ctx, r.db,
		"CALL sp_campo_personalizado_actualizar(?, ?, ?, ?, ?, ?, ?, ?, ?, ?)", args...)
}

// EliminarCampo borra un campo personalizado del tenant.
func (r *Repositorio) EliminarCampo(ctx context.Context, tenantID int64, actor auditoria.Actor, campoID int64) error {
	args := append([]any{tenantID}, actor.Args()...)
	args = append(args, campoID)
	return bd.Ejecutar(ctx, r.db, "CALL sp_campo_personalizado_eliminar(?, ?, ?, ?, ?)", args...)
}

// opcionesJSON serializa las opciones para el parámetro JSON del SP.
func opcionesJSON(opciones []string) (sql.NullString, error) {
	if len(opciones) == 0 {
		return sql.NullString{}, nil
	}
	for _, opcion := range opciones {
		if len([]rune(opcion)) > largoMaximoOpcion {
			return sql.NullString{}, bd.NuevoErrorNegocio("CAMPO_OPCIONES_INVALIDAS")
		}
	}
	crudo, err := json.Marshal(opciones)
	if err != nil {
		return sql.NullString{}, err
	}
	return sql.NullString{String: string(crudo), Valid: true}, nil
}
