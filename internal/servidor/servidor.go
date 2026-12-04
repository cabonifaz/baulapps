// Package servidor arma el enrutamiento HTTP, los handlers y el ciclo de vida del monolito.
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

	"github.com/cabonifaz/baulapps/internal/acceso"
	"github.com/cabonifaz/baulapps/internal/apps"
	"github.com/cabonifaz/baulapps/internal/auditoria"
	"github.com/cabonifaz/baulapps/internal/cifrado"
	"github.com/cabonifaz/baulapps/internal/config"
	"github.com/cabonifaz/baulapps/internal/llaves"
	"github.com/cabonifaz/baulapps/internal/marca"
	"github.com/cabonifaz/baulapps/internal/middleware"
	"github.com/cabonifaz/baulapps/internal/tenants"
	"github.com/cabonifaz/baulapps/internal/usuarios"
	"github.com/cabonifaz/baulapps/internal/vistas"
	"github.com/cabonifaz/baulapps/web"
)

const (
	maxCuerpo            = 1 << 20 // 1 MiB
	vigenciaCacheTenants = 30 * time.Second
	vigenciaCacheMarca   = 60 * time.Second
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

	tenants    *tenants.Repositorio
	directorio *tenants.Directorio
	marcas     *marca.Repositorio
	cacheMarca *marca.Cache
	auditoria  *auditoria.Repositorio
	acceso     *acceso.Repositorio
	usuarios   *usuarios.Repositorio
	caja       *cifrado.Caja
	apps       *apps.Repositorio
	firmante   *llaves.Firmante
	consultor  *apps.Consultor
	accesos    *apps.CacheDeAccesos

	autenticar   func(http.Handler) http.Handler
	limiteAcceso *middleware.Limitador
}

// Opcion ajusta el servidor al construirlo.
type Opcion func(*Servidor)

// ConAutenticador define el middleware que identifica al usuario de cada solicitud de
// tenant. Mientras no se defina, ninguna solicitud tiene usuario y las pantallas
// protegidas responden 401.
func ConAutenticador(autenticar func(http.Handler) http.Handler) Opcion {
	return func(s *Servidor) { s.autenticar = autenticar }
}

// Nuevo construye el servidor y analiza las plantillas.
func Nuevo(cfg config.Config, db *sql.DB, logger *slog.Logger, opciones ...Opcion) (*Servidor, error) {
	if cfg.URLPublica == "" {
		return nil, errors.New("BAUL_URL_PUBLICA es obligatoria (por ejemplo https://baul.ejemplo.com)")
	}
	caja, err := cifrado.Nueva(cfg.LlaveMaestra)
	if err != nil {
		return nil, fmt.Errorf("BAUL_LLAVE_MAESTRA: %w", err)
	}
	repoTenants := tenants.NuevoRepositorio(db)
	repoMarca := marca.NuevoRepositorio(db)
	s := &Servidor{
		cfg:        cfg,
		db:         db,
		logger:     logger,
		tenants:    repoTenants,
		directorio: tenants.NuevoDirectorio(repoTenants, vigenciaCacheTenants),
		marcas:     repoMarca,
		cacheMarca: marca.NuevaCache(repoMarca, vigenciaCacheMarca),
		auditoria:  auditoria.NuevoRepositorio(db),
		acceso:     acceso.NuevoRepositorio(db),
		usuarios:   usuarios.NuevoRepositorio(db),
		caja:       caja,
		apps:       apps.NuevoRepositorio(db),
		firmante:   llaves.NuevoFirmante(db, caja, cfg.URLPublica),
		consultor:  apps.NuevoConsultor(!cfg.EsProduccion()),
		accesos:    apps.NuevaCacheDeAccesos(),
	}
	s.autenticar = s.autenticarSesion
	intentos := max(cfg.LimiteAccesoPorMinuto, 1)
	s.limiteAcceso = middleware.NuevoLimitador(float64(intentos)/60, intentos)
	for _, opcion := range opciones {
		opcion(s)
	}
	renderizador, err := vistas.Nuevo(web.Archivos, s.cacheMarca, logger)
	if err != nil {
		return nil, err
	}
	s.vistas = renderizador
	return s, nil
}

// Handler devuelve la cadena completa: middleware global, plataforma y tenant.
func (s *Servidor) Handler() (http.Handler, error) {
	plataforma, err := s.rutasPlataforma()
	if err != nil {
		return nil, err
	}
	enrutador := middleware.EnrutadorTenant{
		Buscador:        s.directorio,
		DominioBase:     s.cfg.DominioBase,
		Paginas:         s.vistas,
		Logger:          s.logger,
		RutasPlataforma: []string{"/estaticos/", "/salud", "/.well-known/"},
	}
	limitador := middleware.NuevoLimitador(s.cfg.LimitePorSegundo, s.cfg.LimiteRafaga)

	// Rechaza formularios enviados desde otros sitios (CSRF) usando Sec-Fetch-Site y Origin.
	antiCSRF := http.NewCrossOriginProtection()
	antiCSRF.SetDenyHandler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.logger.WarnContext(r.Context(), "solicitud de otro origen rechazada",
			slog.String("evento", "csrf_rechazado"), slog.String("id", middleware.SolicitudDe(r.Context()).ID))
		s.vistas.Error(w, r, http.StatusForbidden)
	}))

	h := enrutador.Enrutar(plataforma, s.autenticar(s.rutasTenant()))
	h = middleware.LimitarPorIP(limitador, s.vistas)(h)
	h = antiCSRF.Handler(h)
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
	mux.HandleFunc("GET "+rutaLlavesJWKS, s.llavesPublicas)
	mux.Handle("GET /estaticos/", http.StripPrefix("/estaticos/", s.estaticos(estaticos)))
	mux.HandleFunc("GET /{$}", s.portada)
	mux.HandleFunc("/", s.noEncontrado)
	return mux, nil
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
	s.vistas.Mostrar(w, r, http.StatusOK, "portada", vistas.Pagina{Titulo: "Inicio"})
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
		Addr:              net.JoinHostPort(s.direccionDeEscucha(), s.cfg.Puerto),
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

// direccionDeEscucha limita el servidor a esta máquina en desarrollo local, donde no hay
// HTTPS y la cookie de sesión viaja sin el atributo Secure.
func (s *Servidor) direccionDeEscucha() string {
	if s.cfg.Entorno == "local" {
		return "127.0.0.1"
	}
	return ""
}
