package marca

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/cabonifaz/baulapps/internal/auditoria"
	"github.com/cabonifaz/baulapps/internal/bd"
)

// Estados de la marca: el borrador es la copia de trabajo, la publicada es la visible.
const (
	EstadoBorrador  = "borrador"
	EstadoPublicada = "publicada"
)

// Colores por defecto, usados cuando un tenant aún no tiene marca cargada.
const (
	PrimarioPorDefecto   = "#1F3A5F"
	SecundarioPorDefecto = "#5B4636"
	AcentoPorDefecto     = "#B45309"
)

// ErrNoEncontrada indica que no existe la marca o la imagen pedida.
var ErrNoEncontrada = errors.New("marca no encontrada")

// Marca es la identidad visual de un tenant en uno de sus dos estados.
// Logo, Icono y Favicon contienen el sha256 de la imagen, o "" si no hay.
type Marca struct {
	Primario   string
	Secundario string
	Acento     string
	TextoLogin string
	Version    int
	Logo       string
	Icono      string
	Favicon    string
}

// PorDefecto devuelve la marca base de la plataforma.
func PorDefecto() Marca {
	return Marca{Primario: PrimarioPorDefecto, Secundario: SecundarioPorDefecto, Acento: AcentoPorDefecto, Version: 0}
}

// HuellaImagen devuelve el sha256 de la imagen del tipo indicado, o "".
func (m Marca) HuellaImagen(tipo string) string {
	switch tipo {
	case TipoLogo:
		return m.Logo
	case TipoIcono:
		return m.Icono
	case TipoFavicon:
		return m.Favicon
	}
	return ""
}

// IgualA indica si dos marcas tienen los mismos colores, texto e imágenes.
func (m Marca) IgualA(otra Marca) bool {
	m.Version, otra.Version = 0, 0
	return m == otra
}

// Repositorio llama a los stored procedures de marca.
type Repositorio struct {
	db *sql.DB
}

// NuevoRepositorio crea el repositorio sobre el pool de la aplicación.
func NuevoRepositorio(db *sql.DB) *Repositorio { return &Repositorio{db: db} }

// Obtener devuelve la marca del tenant en el estado pedido.
func (r *Repositorio) Obtener(ctx context.Context, tenantID int64, estado string) (Marca, error) {
	var m Marca
	hubo, err := bd.UnaFila(ctx, r.db, "CALL sp_tenant_marca_obtener(?, ?)", []any{tenantID, estado},
		&m.Primario, &m.Secundario, &m.Acento, &m.TextoLogin, &m.Version, &m.Logo, &m.Icono, &m.Favicon)
	if err == nil && !hubo {
		err = ErrNoEncontrada
	}
	return m, err
}

// GuardarBorrador valida el contraste de la paleta y guarda colores y texto en el borrador.
func (r *Repositorio) GuardarBorrador(ctx context.Context, tenantID int64, actor auditoria.Actor, m Marca) error {
	if err := ValidarPaleta(m.Primario, m.Secundario, m.Acento); err != nil {
		return err
	}
	args := append([]any{tenantID}, actor.Args()...)
	args = append(args, m.Primario, m.Secundario, m.Acento, m.TextoLogin)
	return bd.Ejecutar(ctx, r.db, "CALL sp_tenant_marca_guardar_borrador(?, ?, ?, ?, ?, ?, ?, ?)", args...)
}

// Publicar convierte el borrador en la marca visible.
func (r *Repositorio) Publicar(ctx context.Context, tenantID int64, actor auditoria.Actor) error {
	args := append([]any{tenantID}, actor.Args()...)
	return bd.Ejecutar(ctx, r.db, "CALL sp_tenant_marca_publicar(?, ?, ?, ?)", args...)
}

// DescartarBorrador deja el borrador igual a la marca publicada.
func (r *Repositorio) DescartarBorrador(ctx context.Context, tenantID int64, actor auditoria.Actor) error {
	args := append([]any{tenantID}, actor.Args()...)
	return bd.Ejecutar(ctx, r.db, "CALL sp_tenant_marca_descartar_borrador(?, ?, ?, ?)", args...)
}

// GuardarImagen guarda en el borrador una imagen ya procesada por ProcesarImagen.
func (r *Repositorio) GuardarImagen(ctx context.Context, tenantID int64, actor auditoria.Actor, img Imagen) error {
	args := append([]any{tenantID}, actor.Args()...)
	args = append(args, img.Tipo, img.Contenido, img.SHA256, img.Ancho, img.Alto)
	return bd.Ejecutar(ctx, r.db, "CALL sp_tenant_imagen_guardar_borrador(?, ?, ?, ?, ?, ?, ?, ?, ?)", args...)
}

// QuitarImagen elimina una imagen del borrador.
func (r *Repositorio) QuitarImagen(ctx context.Context, tenantID int64, actor auditoria.Actor, tipo string) error {
	args := append([]any{tenantID}, actor.Args()...)
	args = append(args, tipo)
	return bd.Ejecutar(ctx, r.db, "CALL sp_tenant_imagen_quitar_borrador(?, ?, ?, ?, ?)", args...)
}

// Imagen devuelve el contenido PNG y el sha256 de una imagen de la marca.
func (r *Repositorio) Imagen(ctx context.Context, tenantID int64, tipo, estado string) (contenido []byte, huella string, err error) {
	var mime string
	hubo, err := bd.UnaFila(ctx, r.db, "CALL sp_tenant_imagen_obtener(?, ?, ?)", []any{tenantID, tipo, estado},
		&contenido, &mime, &huella)
	if err != nil {
		return nil, "", err
	}
	if !hubo {
		return nil, "", ErrNoEncontrada
	}
	if mime != "image/png" {
		return nil, "", fmt.Errorf("imagen de marca con tipo inesperado: %s", mime)
	}
	return contenido, huella, nil
}
