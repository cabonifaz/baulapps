// Package servidor arma el enrutamiento HTTP y el ciclo de vida del monolito.
package servidor

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/cabonifaz/baulapps/internal/config"
	"github.com/cabonifaz/baulapps/internal/middleware"
	"github.com/cabonifaz/baulapps/internal/tenants"
	"github.com/cabonifaz/baulapps/internal/vistas"
	"github.com/cabonifaz/baulapps/web"
)

const (
	maxCuerpo            = 1 << 20 // 1 MiB
	vigenciaCacheTenants = 30 * time.Second
	esperaApagado        = 15 * time.Second
	esperaChequeoDeSalud = 5 * time.Second
	cacheEstaticos       = "public, max-age=3600"
)

// Servidor agrupa las dependencias de los handlers.
type Servidor struct {
	cfg    config.Config
	db     *sql.DB
	logger *slog.Logger
	vistas *vistas.Renderizador
}

// Nuevo construye el servidor y analiza las plantillas.
func Nuevo(cfg config.Config, db *sql.DB, logger *slog.Logger) (*Servidor, error) {
	renderizador, err := vistas.Nuevo(web.Archivos, logger)
	if err != nil {
		return nil, err
	}
	return &Servidor{cfg: cfg, db: db, logger: logger, vistas: renderizador}, nil
}

// Handler devuelve la cadena completa: middleware global, plataforma y tenant.
func (s *Servidor) Handler() (http.Handler, error) {
	plataforma, err := s.rutasPlataforma()
	if err != nil {
		return nil, err
	}
	enrutador := middleware.EnrutadorTenant{
		Buscador:        tenants.NuevoDirectorio(tenants.NuevoRepositorio(s.db), vigenciaCacheTenants),
		DominioBase:     s.cfg.DominioBase,
		Paginas:         s.vistas,
		Logger:          s.logger,
		RutasPlataforma: []string{"/estaticos/", "/salud"},
	}
	limitador := middleware.NuevoLimitador(s.cfg.LimitePorSegundo, s.cfg.LimiteRafaga)

	h := middleware.LimitarPorIP(limitador, s.vistas)(enrutador.Enrutar(plataforma, s.rutasTenant()))
	h = middleware.LimitarCuerpo(maxCuerpo)(h)
	h = middleware.Recuperar(s.logger, s.vistas)(h)
	h = middleware.CabecerasSeguridad(s.cfg.EsProduccion())(h)
	h = middleware.Registrar(s.logger, s.cfg.ProxiesConfiables)(h)
	return h, nil
}

func (s *Servidor) rutasPlataforma() (http.Handler, error) {
	estaticos, err := fs.Sub(web.Archivos, "estaticos")
	if err != nil {
		return nil, fmt.Errorf("abrir estáticos: %w", err)
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /salud", s.salud)
	mux.Handle("GET /estaticos/", http.StripPrefix("/estaticos/", s.estaticos(estaticos)))
	mux.HandleFunc("GET /{$}", s.portada)
	mux.HandleFunc("/", s.noEncontrado)
	return mux, nil
}

func (s *Servidor) rutasTenant() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", s.inicioTenant)
	mux.HandleFunc("/", s.noEncontrado)
	return mux
}

func (s *Servidor) salud(w http.ResponseWriter, r *http.Request) {
	ctx, cancelar := context.WithTimeout(r.Context(), esperaChequeoDeSalud)
	defer cancelar()
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	if err := s.db.PingContext(ctx); err != nil {
		s.logger.ErrorContext(r.Context(), "chequeo de salud fallido", slog.Any("error", err))
		w.WriteHeader(http.StatusServiceUnavailable)
		_, _ = w.Write([]byte("no disponible\n"))
		return
	}
	_, _ = w.Write([]byte("ok\n"))
}

// estaticos sirve los archivos incrustados sin listar directorios.
func (s *Servidor) estaticos(archivos fs.FS) http.Handler {
	servidorArchivos := http.FileServerFS(archivos)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "" || strings.HasSuffix(r.URL.Path, "/") {
			s.noEncontrado(w, r)
			return
		}
		w.Header().Set("Cache-Control", cacheEstaticos)
		servidorArchivos.ServeHTTP(w, r)
	})
}

func (s *Servidor) portada(w http.ResponseWriter, r *http.Request) {
	s.vistas.Mostrar(w, r, http.StatusOK, "portada", "Inicio", nil)
}

func (s *Servidor) inicioTenant(w http.ResponseWriter, r *http.Request) {
	s.vistas.Mostrar(w, r, http.StatusOK, "inicio_tenant", "Inicio", nil)
}

func (s *Servidor) noEncontrado(w http.ResponseWriter, r *http.Request) {
	s.vistas.Error(w, r, http.StatusNotFound)
}

// Ejecutar atiende hasta que el contexto se cancela y luego apaga con gracia.
func (s *Servidor) Ejecutar(ctx context.Context) error {
	handler, err := s.Handler()
	if err != nil {
		return err
	}
	httpServidor := &http.Server{
		Addr:              net.JoinHostPort("", s.cfg.Puerto),
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    64 << 10,
	}

	fallo := make(chan error, 1)
	go func() { fallo <- httpServidor.ListenAndServe() }()
	s.logger.Info("servidor iniciado", slog.String("puerto", s.cfg.Puerto), slog.String("entorno", s.cfg.Entorno))

	select {
	case err := <-fallo:
		return fmt.Errorf("servidor HTTP: %w", err)
	case <-ctx.Done():
	}

	ctxApagado, cancelar := context.WithTimeout(context.WithoutCancel(ctx), esperaApagado)
	defer cancelar()
	if err := httpServidor.Shutdown(ctxApagado); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("apagar servidor: %w", err)
	}
	s.logger.Info("servidor detenido")
	return nil
}
