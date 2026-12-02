// Package vistas renderiza las pantallas con html/template.
package vistas

import (
	"bytes"
	"fmt"
	"html/template"
	"io/fs"
	"log/slog"
	"net/http"

	"github.com/cabonifaz/baulapps/internal/middleware"
	"github.com/cabonifaz/baulapps/internal/tenants"
)

const carpetaPlantillas = "plantillas"

var paginas = []string{"portada", "inicio_tenant", "error"}

// Pagina son los datos comunes que recibe toda plantilla.
type Pagina struct {
	Titulo  string
	Tenant  *tenants.Tenant
	Prefijo string
	Datos   any
}

type datosError struct {
	Mensaje    string
	Referencia string
}

// Renderizador mantiene las plantillas ya analizadas.
type Renderizador struct {
	plantillas map[string]*template.Template
	logger     *slog.Logger
}

// Nuevo analiza todas las plantillas al arrancar; un error aquí impide iniciar.
func Nuevo(archivos fs.FS, logger *slog.Logger) (*Renderizador, error) {
	r := &Renderizador{plantillas: make(map[string]*template.Template), logger: logger}
	for _, nombre := range paginas {
		plantilla, err := template.ParseFS(archivos,
			carpetaPlantillas+"/base.html", carpetaPlantillas+"/"+nombre+".html")
		if err != nil {
			return nil, fmt.Errorf("analizar plantilla %s: %w", nombre, err)
		}
		r.plantillas[nombre] = plantilla
	}
	return r, nil
}

// Mostrar dibuja una página completa con el tenant de la solicitud, si lo hay.
func (v *Renderizador) Mostrar(w http.ResponseWriter, r *http.Request, estado int, nombre, titulo string, datos any) {
	pagina := Pagina{Titulo: titulo, Datos: datos}
	if alcance, ok := middleware.AlcanceDe(r.Context()); ok {
		pagina.Tenant = &alcance.Tenant
		pagina.Prefijo = alcance.Prefijo
	}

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

// Error dibuja una página de error genérica: nunca incluye detalle técnico.
func (v *Renderizador) Error(w http.ResponseWriter, r *http.Request, estado int) {
	titulo, mensaje := textoDeError(estado)
	v.Mostrar(w, r, estado, "error", titulo, datosError{
		Mensaje:    mensaje,
		Referencia: middleware.SolicitudDe(r.Context()).ID,
	})
}

func textoDeError(estado int) (titulo, mensaje string) {
	switch estado {
	case http.StatusNotFound:
		return "Página no encontrada", "La dirección que abriste no existe."
	case http.StatusForbidden:
		return "Acceso no permitido", "No tienes permiso para ver esta página."
	case http.StatusTooManyRequests:
		return "Demasiadas solicitudes", "Espera unos segundos y vuelve a intentarlo."
	case http.StatusServiceUnavailable:
		return "Servicio no disponible", "Vuelve a intentarlo en unos minutos."
	}
	return "Ocurrió un error", "No pudimos completar la operación. Vuelve a intentarlo."
}
