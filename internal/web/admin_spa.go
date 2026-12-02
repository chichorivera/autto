package web

import (
	"embed"
	"io/fs"
	"net/http"
	"path"
	"strings"
)

// adminDist contiene el build del panel (admin/ → vite build → aquí).
//
//go:embed all:admin_dist
var adminDist embed.FS

const adminPlaceholder = `<!doctype html><meta charset="utf-8"><title>Autto</title>
<p style="font:16px system-ui;padding:2rem">El panel no está compilado. Ejecuta <code>make admin</code>
o, en desarrollo, <code>make dev</code> y abre <a href="http://localhost:5173/admin/">localhost:5173/admin</a>.</p>`

// adminSPA sirve el panel. Los assets con hash se cachean para siempre y
// cualquier otra ruta devuelve index.html (el router del SPA la resuelve).
func (s *Server) adminSPA() http.Handler {
	dist, _ := fs.Sub(adminDist, "admin_dist")
	index, err := fs.ReadFile(dist, "index.html")
	files := http.FileServerFS(dist)

	return http.StripPrefix("/admin", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err != nil {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = w.Write([]byte(adminPlaceholder))
			return
		}
		p := strings.TrimPrefix(path.Clean(r.URL.Path), "/")
		if p != "" && p != "index.html" {
			if _, statErr := fs.Stat(dist, p); statErr == nil {
				if strings.HasPrefix(p, "assets/") {
					w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
				}
				files.ServeHTTP(w, r)
				return
			}
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-cache")
		_, _ = w.Write(index)
	}))
}
