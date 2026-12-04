// Comando app-demo es una aplicación mínima de ejemplo integrada con Baúl. Muestra lo que
// toda aplicación debe hacer en su consulta de acceso (/api/sso/access): verificar el
// token de servicio con las llaves públicas de Baúl y responder si la persona está
// registrada y con qué rol. Sirve como referencia y para probar el baúl en local; no es
// parte del monolito.
//
// Variables: BAUL_ISSUER, BAUL_JWKS_URL y BAUL_CLIENT_ID (las entrega Baúl al registrar la
// app), APP_PUERTO (por defecto 9001) y APP_USUARIOS con la forma
// "correo=Rol;otro@correo=Otro rol".
package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/go-jose/go-jose/v4"
	"github.com/go-jose/go-jose/v4/jwt"
)

const (
	vigenciaLlaves = 5 * time.Minute
	esperaLlaves   = 5 * time.Second
	maximoLlaves   = 64 << 10
)

type aplicacion struct {
	emisor, urlLlaves, clientID string
	usuarios                    map[string]string // correo → rol
	cliente                     *http.Client

	mu     sync.Mutex
	llaves jose.JSONWebKeySet
	leidas time.Time
}

type reclamos struct {
	Correo       string `json:"email"`
	TenantCodigo string `json:"tenant_codigo"`
	Uso          string `json:"uso"`
}

func main() {
	app := &aplicacion{
		emisor:    os.Getenv("BAUL_ISSUER"),
		urlLlaves: os.Getenv("BAUL_JWKS_URL"),
		clientID:  os.Getenv("BAUL_CLIENT_ID"),
		usuarios:  leerUsuarios(os.Getenv("APP_USUARIOS")),
		cliente:   &http.Client{Timeout: esperaLlaves},
	}
	if app.emisor == "" || app.urlLlaves == "" || app.clientID == "" {
		slog.Error("faltan BAUL_ISSUER, BAUL_JWKS_URL o BAUL_CLIENT_ID")
		os.Exit(1)
	}
	puerto := os.Getenv("APP_PUERTO")
	if puerto == "" {
		puerto = "9001"
	}
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/sso/access", app.consultaDeAcceso)
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, "Aplicación de ejemplo integrada con Baúl.\n")
	})
	servidor := &http.Server{
		Addr: "127.0.0.1:" + puerto, Handler: mux,
		ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second, WriteTimeout: 10 * time.Second,
	}
	slog.Info("app de ejemplo escuchando", slog.String("direccion", servidor.Addr))
	if err := servidor.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		slog.Error("el servidor se detuvo", slog.Any("error", err))
		os.Exit(1)
	}
}

func leerUsuarios(texto string) map[string]string {
	usuarios := make(map[string]string)
	for par := range strings.SplitSeq(texto, ";") {
		if correo, rol, ok := strings.Cut(par, "="); ok {
			usuarios[strings.ToLower(strings.TrimSpace(correo))] = strings.TrimSpace(rol)
		}
	}
	return usuarios
}

// consultaDeAcceso responde a Baúl si la persona del token está registrada en esta app.
func (a *aplicacion) consultaDeAcceso(w http.ResponseWriter, r *http.Request) {
	token, hay := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	if !hay {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}
	persona, err := a.verificar(r.Context(), token)
	if err != nil {
		// El motivo va al log de la app; el token nunca se registra.
		slog.Warn("token de servicio rechazado", slog.Any("error", err))
		w.WriteHeader(http.StatusUnauthorized)
		return
	}
	respuesta := map[string]any{"acceso": false}
	// Una app real busca el correo dentro de la organización persona.TenantCodigo.
	if rol, registrada := a.usuarios[strings.ToLower(persona.Correo)]; registrada {
		respuesta = map[string]any{"acceso": true, "rol": rol}
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(respuesta)
}

// verificar comprueba firma, emisor, audiencia, vigencia y uso del token.
func (a *aplicacion) verificar(ctx context.Context, crudo string) (reclamos, error) {
	token, err := jwt.ParseSigned(crudo, []jose.SignatureAlgorithm{jose.RS256})
	if err != nil {
		return reclamos{}, fmt.Errorf("token ilegible: %w", err)
	}
	llaves, err := a.llavesVigentes(ctx)
	if err != nil {
		return reclamos{}, err
	}
	var (
		comunes jwt.Claims
		propios reclamos
	)
	if err := token.Claims(llaves, &comunes, &propios); err != nil {
		return reclamos{}, fmt.Errorf("firma inválida: %w", err)
	}
	esperado := jwt.Expected{Issuer: a.emisor, AnyAudience: jwt.Audience{a.clientID}, Time: time.Now()}
	if err := comunes.Validate(esperado); err != nil {
		return reclamos{}, fmt.Errorf("token no aceptado: %w", err)
	}
	if propios.Uso != "acceso" {
		return reclamos{}, errors.New("el token no es de consulta de acceso")
	}
	return propios, nil
}

// llavesVigentes lee las llaves públicas de Baúl y las recuerda unos minutos.
func (a *aplicacion) llavesVigentes(ctx context.Context) (jose.JSONWebKeySet, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if len(a.llaves.Keys) > 0 && time.Since(a.leidas) < vigenciaLlaves {
		return a.llaves, nil
	}
	solicitud, err := http.NewRequestWithContext(ctx, http.MethodGet, a.urlLlaves, http.NoBody)
	if err != nil {
		return jose.JSONWebKeySet{}, fmt.Errorf("preparar lectura de llaves: %w", err)
	}
	respuesta, err := a.cliente.Do(solicitud)
	if err != nil {
		return jose.JSONWebKeySet{}, fmt.Errorf("leer llaves de Baúl: %w", err)
	}
	defer func() { _ = respuesta.Body.Close() }()
	var llaves jose.JSONWebKeySet
	if err := json.NewDecoder(io.LimitReader(respuesta.Body, maximoLlaves)).Decode(&llaves); err != nil || len(llaves.Keys) == 0 {
		return jose.JSONWebKeySet{}, errors.New("no se recibieron llaves públicas válidas de Baúl")
	}
	a.llaves, a.leidas = llaves, time.Now()
	return llaves, nil
}
