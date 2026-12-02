package catalog

import (
	"net/url"
	"strconv"
	"strings"
)

// Sort es un criterio de orden del listado.
type Sort string

// Criterios de orden disponibles.
const (
	SortRecent    Sort = "recientes"
	SortPriceAsc  Sort = "precio-asc"
	SortPriceDesc Sort = "precio-desc"
	SortKmAsc     Sort = "km-asc"
	SortYearDesc  Sort = "anio-desc"
)

// Sorts son los órdenes con su etiqueta visible.
var Sorts = []Option{
	{string(SortRecent), "Más recientes"},
	{string(SortPriceAsc), "Menor precio"},
	{string(SortPriceDesc), "Mayor precio"},
	{string(SortKmAsc), "Menor kilometraje"},
	{string(SortYearDesc), "Más nuevos"},
}

// DefaultPerPage es el tamaño de página del listado público.
const DefaultPerPage = 24

// Filter describe una búsqueda de vehículos. Sus campos se reflejan en la URL
// con nombres en español para que los enlaces sean legibles y compartibles.
type Filter struct {
	Brand        string // slug de marca
	Model        string // slug de modelo
	Query        string // texto libre (versión, color, modelo…)
	PriceMin     int64
	PriceMax     int64
	YearMin      int
	YearMax      int
	KmMax        int
	Body         string
	Transmission string
	Fuel         string
	Sort         Sort
	Page         int
	PerPage      int

	// Statuses restringe los estados; vacío = todos los públicos.
	Statuses []Status
	// IncludeSoldSince mantiene en el listado los vendidos hace menos de N días (cinta "Vendido").
	IncludeSoldDays int
	// FeaturedOnly limita a destacados.
	FeaturedOnly bool
	// ExcludeFeatured omite los destacados (para no repetirlos en el home).
	ExcludeFeatured bool
	// ExcludeID omite un vehículo (para "similares").
	ExcludeID int64
}

// ParseFilter lee un filtro desde los parámetros de la URL.
func ParseFilter(q url.Values) Filter {
	f := Filter{
		Brand:        Slugify(q.Get("marca")),
		Model:        Slugify(q.Get("modelo")),
		Query:        strings.TrimSpace(q.Get("q")),
		PriceMin:     parseInt64(q.Get("precio_min")),
		PriceMax:     parseInt64(q.Get("precio_max")),
		YearMin:      int(parseInt64(q.Get("anio_min"))),
		YearMax:      int(parseInt64(q.Get("anio_max"))),
		KmMax:        int(parseInt64(q.Get("km_max"))),
		Body:         oneOf(Bodies, q.Get("carroceria")),
		Transmission: oneOf(Transmissions, q.Get("transmision")),
		Fuel:         oneOf(Fuels, q.Get("combustible")),
		Sort:         Sort(oneOf(Sorts, q.Get("orden"))),
		Page:         int(parseInt64(q.Get("pagina"))),
	}
	return f.withDefaults()
}

func (f Filter) withDefaults() Filter {
	if f.Sort == "" {
		f.Sort = SortRecent
	}
	if f.Page < 1 {
		f.Page = 1
	}
	if f.PerPage <= 0 || f.PerPage > 100 {
		f.PerPage = DefaultPerPage
	}
	return f
}

// Values serializa el filtro a parámetros de URL, omitiendo marca y modelo
// (que viajan en la ruta) y los valores por defecto.
func (f Filter) Values() url.Values {
	v := url.Values{}
	set := func(k, val string) {
		if val != "" && val != "0" {
			v.Set(k, val)
		}
	}
	set("q", f.Query)
	set("precio_min", strconv.FormatInt(f.PriceMin, 10))
	set("precio_max", strconv.FormatInt(f.PriceMax, 10))
	set("anio_min", strconv.Itoa(f.YearMin))
	set("anio_max", strconv.Itoa(f.YearMax))
	set("km_max", strconv.Itoa(f.KmMax))
	set("carroceria", f.Body)
	set("transmision", f.Transmission)
	set("combustible", f.Fuel)
	if f.Sort != SortRecent {
		set("orden", string(f.Sort))
	}
	if f.Page > 1 {
		set("pagina", strconv.Itoa(f.Page))
	}
	return v
}

// Path devuelve la URL canónica del listado: /autos/{marca}/{modelo}?…
func (f Filter) Path() string {
	p := "/autos"
	if f.Brand != "" {
		p += "/" + f.Brand
		if f.Model != "" {
			p += "/" + f.Model
		}
	}
	if q := f.Values().Encode(); q != "" {
		p += "?" + q
	}
	return p
}

// WithPage devuelve la URL del listado en la página n.
func (f Filter) WithPage(n int) string {
	f.Page = n
	return f.Path()
}

// ActiveCount cuenta los filtros aplicados (sin contar orden ni página).
func (f Filter) ActiveCount() int {
	n := 0
	for _, active := range []bool{
		f.Brand != "", f.Model != "", f.Query != "", f.PriceMin > 0, f.PriceMax > 0,
		f.YearMin > 0, f.YearMax > 0, f.KmMax > 0, f.Body != "", f.Transmission != "", f.Fuel != "",
	} {
		if active {
			n++
		}
	}
	return n
}

// Page es una página de resultados.
type Page struct {
	Items      []Vehicle `json:"items"`
	Total      int       `json:"total"`
	Page       int       `json:"page"`
	PerPage    int       `json:"perPage"`
	TotalPages int       `json:"totalPages"`
}

// HasPrev indica si existe página anterior.
func (p Page) HasPrev() bool { return p.Page > 1 }

// HasNext indica si existe página siguiente.
func (p Page) HasNext() bool { return p.Page < p.TotalPages }

func parseInt64(s string) int64 {
	s = strings.NewReplacer(".", "", " ", "", "$", "").Replace(s)
	n, err := strconv.ParseInt(s, 10, 64)
	if err != nil || n < 0 {
		return 0
	}
	return n
}

func oneOf(opts []Option, v string) string {
	if validOption(opts, v) {
		return v
	}
	return ""
}
