package themes

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"html/template"
	"io/fs"
	"log/slog"
	"net/http"
	"sort"
	"strings"
	"sync"
)

// Pages son los templates de página que todo theme debe resolver (propio o heredado).
var Pages = []string{"home", "listing", "vehicle", "error", "page"}

// SettingDef declara un ajuste configurable del theme (se muestra como formulario en el admin).
type SettingDef struct {
	Key     string   `json:"key"`
	Label   string   `json:"label"`
	Type    string   `json:"type"` // text | color | select | boolean | number
	Default any      `json:"default"`
	Options []string `json:"options,omitempty"`
}

// Manifest es el contenido de theme.json.
type Manifest struct {
	Name        string       `json:"name"`
	Title       string       `json:"title"`
	Version     string       `json:"version"`
	Author      string       `json:"author"`
	Description string       `json:"description"`
	Settings    []SettingDef `json:"settings"`
}

// Defaults devuelve los valores por defecto de los ajustes declarados.
func (m Manifest) Defaults() map[string]any {
	out := make(map[string]any, len(m.Settings))
	for _, s := range m.Settings {
		out[s.Key] = s.Default
	}
	return out
}

// Renderer compila y ejecuta los templates de un theme.
type Renderer struct {
	fsys     fs.FS
	imageURL ImageURLFunc
	reload   bool // re-parsear en cada request (modo desarrollo)

	mu       sync.RWMutex
	pages    map[string]*template.Template
	hashes   map[string]string
	manifest Manifest
}

// NewRenderer crea un renderer. layers se consultan en orden: el primero que
// contenga un archivo gana, así un theme instalado puede sobrescribir solo
// algunos templates y heredar el resto del default.
func NewRenderer(imageURL ImageURLFunc, reload bool, layers ...fs.FS) (*Renderer, error) {
	r := &Renderer{
		fsys:     overlayFS(layers),
		imageURL: imageURL,
		reload:   reload,
		hashes:   map[string]string{},
	}
	if err := r.load(); err != nil {
		return nil, err
	}
	return r, nil
}

// Manifest devuelve el manifiesto del theme activo.
func (r *Renderer) Manifest() Manifest {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.manifest
}

func (r *Renderer) load() error {
	raw, err := fs.ReadFile(r.fsys, "theme.json")
	if err != nil {
		return fmt.Errorf("theme: leer theme.json: %w", err)
	}
	var m Manifest
	if err := json.Unmarshal(raw, &m); err != nil {
		return fmt.Errorf("theme: theme.json inválido: %w", err)
	}

	partials, err := fs.Glob(r.fsys, "templates/partials/*.html")
	if err != nil {
		return err
	}
	sort.Strings(partials)

	pages := make(map[string]*template.Template, len(Pages))
	for _, name := range Pages {
		files := append([]string{"templates/layout.html"}, partials...)
		files = append(files, "templates/"+name+".html")
		t, err := template.New(name).Funcs(r.funcs()).ParseFS(r.fsys, files...)
		if err != nil {
			return fmt.Errorf("theme: compilar %s: %w", name, err)
		}
		pages[name] = t
	}

	r.mu.Lock()
	r.manifest, r.pages, r.hashes = m, pages, map[string]string{}
	r.mu.Unlock()
	return nil
}

// Render ejecuta la página name con la vista v y la escribe con el status dado.
// Se renderiza primero a un buffer para no enviar HTML a medias si falla.
func (r *Renderer) Render(w http.ResponseWriter, status int, name string, v View) {
	if r.reload {
		if err := r.load(); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
	}
	r.mu.RLock()
	t, ok := r.pages[name]
	if v.Settings == nil {
		v.Settings = r.manifest.Defaults()
	}
	r.mu.RUnlock()
	if !ok {
		http.Error(w, "template no encontrado: "+name, http.StatusInternalServerError)
		return
	}

	var buf bytes.Buffer
	if err := t.ExecuteTemplate(&buf, "layout", v); err != nil {
		slog.Error("render", "page", name, "err", err)
		http.Error(w, "Error al mostrar la página", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	_, _ = buf.WriteTo(w)
}

// assetURL devuelve la URL versionada de un asset: /theme/assets/css/app.css?v=1a2b3c4d.
func (r *Renderer) assetURL(p string) string {
	p = strings.TrimPrefix(p, "/")
	r.mu.RLock()
	h, ok := r.hashes[p]
	r.mu.RUnlock()
	if !ok {
		data, err := fs.ReadFile(r.fsys, "assets/"+p)
		if err != nil {
			return "/theme/assets/" + p
		}
		sum := sha256.Sum256(data)
		h = hex.EncodeToString(sum[:4])
		r.mu.Lock()
		r.hashes[p] = h
		r.mu.Unlock()
	}
	return "/theme/assets/" + p + "?v=" + h
}

// AssetsHandler sirve los archivos de assets/ del theme. Las URLs versionadas
// se cachean un año; el resto, una hora.
func (r *Renderer) AssetsHandler() http.Handler {
	sub, err := fs.Sub(r.fsys, "assets")
	if err != nil {
		panic(err)
	}
	files := http.FileServerFS(sub)
	return http.StripPrefix("/theme/assets", http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		if req.URL.Query().Get("v") != "" {
			w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		} else {
			w.Header().Set("Cache-Control", "public, max-age=3600")
		}
		files.ServeHTTP(w, req)
	}))
}

// overlayFS combina varios fs.FS: Open devuelve el primero que tenga el
// archivo y ReadDir une los listados (Glob depende de ello).
type overlayFS []fs.FS

func (o overlayFS) Open(name string) (fs.File, error) {
	var firstErr error
	for _, layer := range o {
		if layer == nil {
			continue
		}
		f, err := layer.Open(name)
		if err == nil {
			return f, nil
		}
		if firstErr == nil {
			firstErr = err
		}
	}
	if firstErr == nil {
		firstErr = &fs.PathError{Op: "open", Path: name, Err: fs.ErrNotExist}
	}
	return nil, firstErr
}

func (o overlayFS) ReadDir(name string) ([]fs.DirEntry, error) {
	seen := map[string]fs.DirEntry{}
	found := false
	for _, layer := range o {
		if layer == nil {
			continue
		}
		entries, err := fs.ReadDir(layer, name)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, err
		}
		found = true
		for _, e := range entries {
			if _, dup := seen[e.Name()]; !dup {
				seen[e.Name()] = e
			}
		}
	}
	if !found {
		return nil, &fs.PathError{Op: "readdir", Path: name, Err: fs.ErrNotExist}
	}
	out := make([]fs.DirEntry, 0, len(seen))
	for _, e := range seen {
		out = append(out, e)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name() < out[j].Name() })
	return out, nil
}

var _ fs.ReadDirFS = overlayFS(nil)
