package web

import (
	"context"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/chichorivera/autto/internal/auth"
)

const sessionCookie = "autto_session"

type ctxKey int

const userKey ctxKey = iota

// currentUser devuelve el usuario autenticado del contexto.
func currentUser(ctx context.Context) (auth.User, bool) {
	u, ok := ctx.Value(userKey).(auth.User)
	return u, ok
}

// requireUser exige una sesión válida y, opcionalmente, un rol.
func (s *Server) requireUser(role auth.Role) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			c, err := r.Cookie(sessionCookie)
			if err != nil {
				writeError(w, http.StatusUnauthorized, "Inicia sesión para continuar")
				return
			}
			u, err := s.Auth.Authenticate(r.Context(), c.Value)
			if err != nil {
				s.clearSessionCookie(w)
				writeError(w, http.StatusUnauthorized, "Tu sesión expiró. Vuelve a iniciar sesión")
				return
			}
			if role != "" && !u.Can(role) {
				writeError(w, http.StatusForbidden, "Tu rol no tiene acceso a esta sección")
				return
			}
			next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), userKey, u)))
		})
	}
}

func (s *Server) setSessionCookie(w http.ResponseWriter, token string) {
	// Secure depende de si el sitio corre con HTTPS (AUTTO_SECURE_COOKIES).
	http.SetCookie(w, &http.Cookie{ //nolint:gosec // G124: ver arriba
		Name:     sessionCookie,
		Value:    token,
		Path:     "/",
		MaxAge:   int(auth.SessionTTL.Seconds()),
		HttpOnly: true,
		Secure:   s.SecureCookies,
		SameSite: http.SameSiteLaxMode,
	})
}

func (s *Server) clearSessionCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{ //nolint:gosec // G124: Secure según configuración
		Name: sessionCookie, Value: "", Path: "/", MaxAge: -1,
		HttpOnly: true, Secure: s.SecureCookies, SameSite: http.SameSiteLaxMode,
	})
}

// rateLimiter es una ventana fija por IP, suficiente para frenar fuerza bruta en el login.
type rateLimiter struct {
	mu     sync.Mutex
	limit  int
	window time.Duration
	hits   map[string]*bucket
}

type bucket struct {
	count int
	reset time.Time
}

func newRateLimiter(limit int, window time.Duration) *rateLimiter {
	return &rateLimiter{limit: limit, window: window, hits: map[string]*bucket{}}
}

// Allow registra un intento de key y devuelve false si superó el límite.
func (l *rateLimiter) Allow(key string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := time.Now()
	if len(l.hits) > 10_000 { // limpieza oportunista
		for k, b := range l.hits {
			if now.After(b.reset) {
				delete(l.hits, k)
			}
		}
	}
	b, ok := l.hits[key]
	if !ok || now.After(b.reset) {
		b = &bucket{reset: now.Add(l.window)}
		l.hits[key] = b
	}
	b.count++
	return b.count <= l.limit
}

func clientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

// realIP toma la IP del visitante de la cabecera header, que debe fijar (y
// sobrescribir) un proxy de confianza: X-Real-IP en Railway, CF-Connecting-IP
// en Cloudflare. Si la cabecera falta o no es una IP, se conserva RemoteAddr.
func realIP(header string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if ip := net.ParseIP(strings.TrimSpace(r.Header.Get(header))); ip != nil {
				r.RemoteAddr = net.JoinHostPort(ip.String(), "0")
			}
			next.ServeHTTP(w, r)
		})
	}
}
