// Package web incrusta las plantillas HTML y los archivos estáticos.
package web

import "embed"

// Archivos contiene /web/plantillas y /web/estaticos.
//
//go:embed plantillas estaticos
var Archivos embed.FS
