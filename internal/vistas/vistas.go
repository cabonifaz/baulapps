// Package vistas renderiza las pantallas con html/template.
package vistas

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"html/template"
	"io/fs"
	"log/slog"
	"net/http"
	"time"

	"github.com/cabonifaz/baulapps/internal/marca"
	"github.com/cabonifaz/baulapps/internal/middleware"
	"github.com/cabonifaz/baulapps/internal/tenants"
)

const (
	carpetaPlantillas = "plantillas"
	carpetaEstaticos  = "estaticos"
)

var paginas = []string{
	"portada", "inicio_tenant", "error",
	"plataforma_tenants",
	"config_identidad", "config_marca", "config_marca_vista_previa",
	"config_preferencias", "config_seguridad", "config_campos", "config_auditoria", "config_eventos",
	"ingresar", "ingresar_mfa", "recuperar", "cuenta", "cuenta_mfa",
	"usuarios", "usuario", "codigo_acceso", "plataforma_administrador",
	"plataforma_apps", "plataforma_app", "app_secreto", "config_baul",
}

// FuenteMarca entrega la marca publicada de un tenant (normalmente la caché en memoria).
type FuenteMarca interface {
	Publicada(ctx context.Context, tenantID int64) (marca.Marca, error)
}

// Pagina son los datos comunes que recibe toda plantilla. Quien llama a Mostrar
// completa Titulo, Seccion, Aviso, Error, Datos y, para la vista previa, Marca y
// VistaPrevia; el resto lo completa el renderizador.
type Pagina struct {
	Titulo      string
	Seccion     string // resalta la entrada del menú
	Aviso       string // mensaje de éxito
	Error       string // mensaje de error para el usuario
	Datos       any
	VistaPrevia bool // usa el tema y las imágenes del borrador
	Marca       *marca.Marca

	Tenant    *tenants.Tenant
	Prefijo   string
	Identidad *middleware.Identidad
}

// RutaTema devuelve la hoja de tema que corresponde a la página.
func (p Pagina) RutaTema() string {
	if p.VistaPrevia {
		return p.Prefijo + "/configuracion/marca/borrador/tema.css"
	}
	return p.Prefijo + "/tema.css"
}

// RutaImagen devuelve la dirección de una imagen de marca, o "" si el tenant no la tiene.
// Incluye la huella para que el navegador pida la nueva versión cuando cambie.
func (p Pagina) RutaImagen(tipo string) string {
	if p.Marca == nil || p.Marca.HuellaImagen(tipo) == "" {
		return ""
	}
	base := p.Prefijo + "/marca/"
	if p.VistaPrevia {
		base = p.Prefijo + "/configuracion/marca/borrador/"
	}
	return base + tipo + "?v=" + p.Marca.HuellaImagen(tipo)[:12]
}

// enlaceMenu es una entrada del menú lateral ya resuelta para la página actual.
type enlaceMenu struct {
	Activo bool
	Ruta   string
	Texto  string
}

type datosError struct {
	Mensaje    string
	Referencia string
}

// Renderizador mantiene las plantillas ya analizadas.
type Renderizador struct {
	plantillas map[string]*template.Template
	marcas     FuenteMarca
	logger     *slog.Logger
}

// Nuevo analiza todas las plantillas al arrancar; un error aquí impide iniciar.
func Nuevo(archivos fs.FS, marcas FuenteMarca, logger *slog.Logger) (*Renderizador, error) {
	r := &Renderizador{plantillas: make(map[string]*template.Template), marcas: marcas, logger: logger}
	huellas, err := huellasDeEstaticos(archivos)
	if err != nil {
		return nil, err
	}
	funciones := template.FuncMap{
		"estatico": func(ruta string) string { return "/" + carpetaEstaticos + "/" + ruta + "?v=" + huellas[ruta] },
		"enlace": func(p Pagina, seccion, ruta, texto string) enlaceMenu {
			return enlaceMenu{Activo: p.Seccion == seccion, Ruta: p.Prefijo + ruta, Texto: texto}
		},
		"fecha": func(t time.Time) string { return t.UTC().Format("2006-01-02 15:04") + " UTC" },
	}
	for _, nombre := range paginas {
		plantilla, err := template.New(nombre).Funcs(funciones).ParseFS(archivos,
			carpetaPlantillas+"/base.html", carpetaPlantillas+"/"+nombre+".html")
		if err != nil {
			return nil, fmt.Errorf("analizar plantilla %s: %w", nombre, err)
		}
		r.plantillas[nombre] = plantilla
	}
	return r, nil
}

// Mostrar dibuja una página completa con el tenant, la marca y el usuario de la solicitud.
func (v *Renderizador) Mostrar(w http.ResponseWriter, r *http.Request, estado int, nombre string, pagina Pagina) {
	v.completar(r, &pagina)

	var salida bytes.Buffer
	if err := v.plantillas[nombre].ExecuteTemplate(&salida, "base", pagina); err != nil {
		v.logger.ErrorContext(r.Context(), "no se pudo renderizar la plantilla",
			slog.String("plantilla", nombre), slog.Any("error", err))
		http.Error(w, "Error interno", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(estado)
	_, _ = salida.WriteTo(w)
}

func (v *Renderizador) completar(r *http.Request, pagina *Pagina) {
	if identidad, ok := middleware.IdentidadDe(r.Context()); ok {
		pagina.Identidad = &identidad
	}
	alcance, ok := middleware.AlcanceDe(r.Context())
	if !ok {
		return
	}
	pagina.Tenant = &alcance.Tenant
	pagina.Prefijo = alcance.Prefijo
	if pagina.Marca != nil {
		return
	}
	publicada, err := v.marcas.Publicada(r.Context(), alcance.Tenant.ID)
	if err != nil {
		v.logger.WarnContext(r.Context(), "no se pudo leer la marca del tenant", slog.Any("error", err))
		publicada = marca.PorDefecto()
	}
	pagina.Marca = &publicada
}

// Error dibuja una página de error genérica: nunca incluye detalle técnico.
func (v *Renderizador) Error(w http.ResponseWriter, r *http.Request, estado int) {
	titulo, mensaje := textoDeError(estado)
	v.Mostrar(w, r, estado, "error", Pagina{Titulo: titulo, Datos: datosError{
		Mensaje:    mensaje,
		Referencia: middleware.SolicitudDe(r.Context()).ID,
	}})
}

func textoDeError(estado int) (titulo, mensaje string) {
	switch estado {
	case http.StatusNotFound:
		return "Página no encontrada", "La dirección que abriste no existe."
	case http.StatusUnauthorized:
		return "Inicia sesión", "Necesitas iniciar sesión para ver esta página."
	case http.StatusForbidden:
		return "Acceso no permitido", "No tienes permiso para ver esta página."
	case http.StatusTooManyRequests:
		return "Demasiadas solicitudes", "Espera unos segundos y vuelve a intentarlo."
	case http.StatusRequestEntityTooLarge:
		return "Archivo demasiado grande", "El archivo o formulario supera el tamaño permitido."
	case http.StatusServiceUnavailable:
		return "Servicio no disponible", "Vuelve a intentarlo en unos minutos."
	}
	return "Ocurrió un error", "No pudimos completar la operación. Vuelve a intentarlo."
}

// huellasDeEstaticos calcula una huella corta de cada archivo estático. Va en la
// dirección (?v=) para que el navegador pida el archivo nuevo en cuanto cambia,
// aunque tenga el anterior en caché.
func huellasDeEstaticos(archivos fs.FS) (map[string]string, error) {
	huellas := make(map[string]string)
	err := fs.WalkDir(archivos, carpetaEstaticos, func(ruta string, entrada fs.DirEntry, err error) error {
		if err != nil || entrada.IsDir() {
			return err
		}
		contenido, err := fs.ReadFile(archivos, ruta)
		if err != nil {
			return err
		}
		suma := sha256.Sum256(contenido)
		huellas[ruta[len(carpetaEstaticos)+1:]] = hex.EncodeToString(suma[:6])
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("calcular huellas de estáticos: %w", err)
	}
	return huellas, nil
}
