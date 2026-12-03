// Package web expone el sitio público, la API del panel y el SPA de administración.
package web

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"github.com/chichorivera/autto/internal/auth"
	"github.com/chichorivera/autto/internal/catalog"
	"github.com/chichorivera/autto/internal/demo"
	"github.com/chichorivera/autto/internal/media"
	"github.com/chichorivera/autto/internal/settings"
	"github.com/chichorivera/autto/internal/themes"
)

// Deps son las dependencias del servidor HTTP.
type Deps struct {
	Catalog       *catalog.Store
	Auth          *auth.Service
	Settings      *settings.Store
	Media         *media.Processor
	Storage       *media.LocalStorage
	Theme         *themes.Renderer
	BaseURL       string // vacío: se deriva de cada petición
	Dev           bool
	SecureCookies bool
	// ClientIPHeader, si no está vacía, es la cabecera con la IP real del
	// visitante que fija un proxy de confianza. Ver realIP.
	ClientIPHeader string
	Version        string
	Demo           *demo.Runtime // nil fuera del modo demo
}

// Server agrupa los handlers.
type Server struct {
	Deps
	loginLimiter *rateLimiter
}

// New crea el servidor.
func New(d Deps) *Server {
	return &Server{Deps: d, loginLimiter: newRateLimiter(10, time.Minute)}
}

// Routes devuelve el router completo de la aplicación.
func (s *Server) Routes() http.Handler {
	r := chi.NewRouter()
	// Sin middleware.RealIP a propósito: confiar en X-Forwarded-For permitiría
	// falsificar la IP y saltarse el rate limit del login. Solo se lee una
	// cabecera si el operador declara que un proxy de confianza la fija.
	if s.ClientIPHeader != "" {
		r.Use(realIP(s.ClientIPHeader))
	}
	r.Use(middleware.RequestID)
	r.Use(requestLogger)
	r.Use(middleware.Recoverer)
	r.Use(securityHeaders)
	r.Use(middleware.Compress(5, "text/html", "text/css", "application/javascript", "application/json", "image/svg+xml", "application/xml"))
	r.Use(middleware.StripSlashes)

	// Archivos estáticos
	r.Handle("/theme/assets/*", s.Theme.AssetsHandler())
	r.Handle("/media/*", mediaHandler(s.Storage.Root))

	// SEO
	r.Get("/robots.txt", s.robots)
	r.Get("/sitemap.xml", s.sitemap)
	r.Get("/healthz", func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("ok")) })

	// Sitio público
	r.Get("/", s.home)
	r.Get("/autos", s.listing)
	r.Get("/autos/{brand}", s.listing)
	r.Get("/autos/{brand}/{model}", s.listing)
	r.Get("/auto/{slugID}", s.vehicle)
	if s.Demo != nil {
		r.Get("/demo/creditos", s.demoCredits)
	}

	// API del panel (JSON). CrossOriginProtection rechaza peticiones
	// mutantes de otros orígenes (CSRF) usando Sec-Fetch-Site / Origin.
	csrf := http.NewCrossOriginProtection()
	r.Route("/api", func(api chi.Router) {
		api.Use(func(next http.Handler) http.Handler { return csrf.Handler(next) })
		api.Use(middleware.NoCache)
		s.mountSetupAPI(api)
		if s.Demo != nil {
			api.Post("/demo/session", s.demoSession)
		}
		api.Route("/admin", s.mountAdminAPI)
	})

	// SPA del panel
	spa := s.adminSPA()
	r.Handle("/admin", spa)
	r.Handle("/admin/*", spa)

	r.NotFound(s.notFound)
	return r
}

func requestLogger(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		ww := middleware.NewWrapResponseWriter(w, r.ProtoMajor)
		next.ServeHTTP(ww, r)
		level := slog.LevelDebug
		if ww.Status() >= 500 {
			level = slog.LevelError
		}
		slog.Log(r.Context(), level, "http",
			"method", r.Method, "path", r.URL.Path, "status", ww.Status(),
			"bytes", ww.BytesWritten(), "dur", time.Since(start).Round(time.Microsecond),
			"req", middleware.GetReqID(r.Context()))
	})
}

func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "strict-origin-when-cross-origin")
		h.Set("X-Frame-Options", "SAMEORIGIN")
		h.Set("Permissions-Policy", "camera=(), microphone=(), geolocation=()")
		next.ServeHTTP(w, r)
	})
}

// mediaHandler sirve las imágenes subidas con caché larga: las claves son
// aleatorias e inmutables, así que nunca cambian de contenido.
func mediaHandler(root string) http.Handler {
	files := http.FileServer(http.Dir(root))
	return http.StripPrefix("/media", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		files.ServeHTTP(w, r)
	}))
}
