// Package themes carga los themes del sitio público y renderiza sus templates.
package themes

import (
	"html/template"
	"time"

	"github.com/chichorivera/autto/internal/catalog"
	"github.com/chichorivera/autto/internal/settings"
)

// Meta son los metadatos SEO de una página.
type Meta struct {
	Title       string
	Description string
	Canonical   string
	OGImage     string
	OGType      string
	NoIndex     bool
	JSONLD      []any // se serializa como <script type="application/ld+json">
}

// MenuItem es un enlace del menú principal o del footer.
type MenuItem struct {
	Label  string
	URL    string
	Active bool
}

// FilterOptions agrupa los valores disponibles para los filtros del listado.
type FilterOptions struct {
	Brands        []catalog.Brand
	Models        []catalog.Model
	Bodies        []catalog.Option
	Transmissions []catalog.Option
	Fuels         []catalog.Option
	Sorts         []catalog.Option
}

// View es el contexto que recibe cada template. Los campos que no aplican a
// una página quedan en su valor cero.
type View struct {
	Site     settings.Site
	Meta     Meta
	Menu     []MenuItem
	Settings map[string]any // ajustes declarados en theme.json
	Path     string         // ruta actual, para marcar el menú
	BaseURL  string
	Year     int
	Dev      bool
	Demo     bool // sitio de demostración: aviso visible y sin indexar

	// Home
	Featured []catalog.Vehicle
	Latest   []catalog.Vehicle
	Brands   []catalog.Brand

	// Listado
	Vehicles catalog.Page
	Filters  catalog.Filter
	Options  FilterOptions
	Heading  string

	// Ficha
	Vehicle     *catalog.Vehicle
	Similar     []catalog.Vehicle
	WhatsAppURL string
	ShareURL    string
	SoldExpired bool

	// Error
	Status  int
	Message string

	// Página de contenido (por ahora, los créditos del demo)
	Page *Page

	// Extra permite a los plugins inyectar HTML en slots (head, footer…).
	Slots map[string]template.HTML
}

// Page es una página de contenido simple: título, bajada y cuerpo HTML.
type Page struct {
	Title string
	Lead  string
	Body  template.HTML
}

// NewView crea una vista con los datos comunes de todas las páginas.
func NewView(site settings.Site, baseURL, path string) View {
	return View{
		Site:    site,
		BaseURL: baseURL,
		Path:    path,
		Year:    time.Now().Year(),
		Menu: []MenuItem{
			{Label: "Autos", URL: "/autos", Active: path == "/autos" || hasPrefix(path, "/autos/") || hasPrefix(path, "/auto/")},
			{Label: "Contacto", URL: "#contacto"},
		},
		Meta: Meta{OGType: "website"},
	}
}

func hasPrefix(s, p string) bool { return len(s) >= len(p) && s[:len(p)] == p }
