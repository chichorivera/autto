package web

import (
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/chichorivera/autto/internal/catalog"
	"github.com/chichorivera/autto/internal/media"
	"github.com/chichorivera/autto/internal/seo"
	"github.com/chichorivera/autto/internal/themes"
)

// view arma la vista base con los ajustes del sitio.
func (s *Server) view(r *http.Request) (themes.View, error) {
	site, err := s.Settings.Site(r.Context())
	if err != nil {
		return themes.View{}, err
	}
	site.Demo = s.Demo != nil
	v := themes.NewView(site, s.base(r), r.URL.Path)
	v.Dev, v.Demo = s.Dev, site.Demo
	v.Meta.Canonical = s.base(r) + r.URL.Path
	return v, nil
}

func (s *Server) home(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	v, err := s.view(r)
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	onSale := []catalog.Status{catalog.StatusAvailable, catalog.StatusReserved}
	featured, err := s.Catalog.Search(ctx, catalog.Filter{FeaturedOnly: true, PerPage: 6, Statuses: onSale})
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	latest, err := s.Catalog.Search(ctx, catalog.Filter{PerPage: 8, ExcludeFeatured: true, Statuses: onSale})
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	brands, err := s.Catalog.Brands(ctx, true)
	if err != nil {
		s.serverError(w, r, err)
		return
	}

	s.publicPhotos(featured.Items)
	s.publicPhotos(latest.Items)
	v.Featured, v.Latest, v.Brands = featured.Items, latest.Items, brands
	// Destacados y recientes son conjuntos disjuntos (featured = 1 / 0) del
	// stock a la venta, así que su suma es el total disponible.
	v.Vehicles = latest
	v.Vehicles.Total = featured.Total + latest.Total
	v.Options = s.filterOptions(brands, nil)
	v.Meta.Title = v.Site.Name + " · " + v.Site.Tagline
	v.Meta.Description = seo.Description(v.Site.HeroSubtitle + " " + v.Site.Tagline)
	v.Meta.Canonical = s.base(r) + "/"
	if len(featured.Items) > 0 && featured.Items[0].Cover() != nil {
		v.Meta.OGImage = s.absImage(r, featured.Items[0].Cover(), 1600)
	}
	v.Meta.JSONLD = []any{seo.Dealer(v.Site, s.base(r))}
	s.Theme.Render(w, http.StatusOK, "home", v)
}

func (s *Server) listing(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	f := catalog.ParseFilter(r.URL.Query())

	// Un formulario GET envía ?marca=…&modelo=…: redirigimos a la URL limpia
	// /autos/{marca}/{modelo} para que haya una sola URL canónica.
	if r.URL.Query().Has("marca") || r.URL.Query().Has("modelo") {
		if chi.URLParam(r, "brand") == "" {
			http.Redirect(w, r, f.Path(), http.StatusFound) //nolint:gosec // G710: Path() siempre es /autos/… con slugs saneados
			return
		}
	}
	f.Brand, f.Model = catalog.Slugify(chi.URLParam(r, "brand")), catalog.Slugify(chi.URLParam(r, "model"))

	v, err := s.view(r)
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	f.IncludeSoldDays = v.Site.SoldDays

	heading := "Autos disponibles"
	crumbs := [][2]string{{"Inicio", "/"}, {"Autos", "/autos"}}
	var models []catalog.Model
	if f.Brand != "" {
		brand, err := s.Catalog.BrandBySlug(ctx, f.Brand)
		if errors.Is(err, catalog.ErrNotFound) {
			s.notFound(w, r)
			return
		} else if err != nil {
			s.serverError(w, r, err)
			return
		}
		heading = brand.Name + " usados"
		crumbs = append(crumbs, [2]string{brand.Name, "/autos/" + brand.Slug})
		if models, err = s.Catalog.Models(ctx, brand.ID, true); err != nil {
			s.serverError(w, r, err)
			return
		}
		if f.Model != "" {
			model, err := s.Catalog.ModelBySlug(ctx, brand.ID, f.Model)
			if errors.Is(err, catalog.ErrNotFound) {
				s.notFound(w, r)
				return
			} else if err != nil {
				s.serverError(w, r, err)
				return
			}
			heading = brand.Name + " " + model.Name + " usados"
			crumbs = append(crumbs, [2]string{model.Name, "/autos/" + brand.Slug + "/" + model.Slug})
		}
	}

	page, err := s.Catalog.Search(ctx, f)
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	brands, err := s.Catalog.Brands(ctx, true)
	if err != nil {
		s.serverError(w, r, err)
		return
	}

	s.publicPhotos(page.Items)
	v.Vehicles, v.Filters, v.Heading = page, f, heading
	v.Options = s.filterOptions(brands, models)
	v.Meta.Title = heading + " · " + v.Site.Name
	v.Meta.Description = fmt.Sprintf("%d %s en %s. Revisa fotos, precio y kilometraje, y escríbenos por WhatsApp.",
		page.Total, pluralize(page.Total, "auto disponible", "autos disponibles"), v.Site.Name)
	v.Meta.Canonical = s.base(r) + f.Path()
	// Las combinaciones de filtros no aportan al índice: solo indexamos marca/modelo.
	v.Meta.NoIndex = f.ActiveCount() > boolCount(f.Brand != "", f.Model != "") || page.Total == 0
	v.Meta.JSONLD = []any{seo.Breadcrumbs(s.base(r), crumbs...)}
	s.Theme.Render(w, http.StatusOK, "listing", v)
}

func (s *Server) vehicle(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	slugID := chi.URLParam(r, "slugID")
	i := strings.LastIndexByte(slugID, '-')
	id, err := strconv.ParseInt(slugID[i+1:], 10, 64)
	if err != nil {
		s.notFound(w, r)
		return
	}
	veh, err := s.Catalog.Get(ctx, id)
	if errors.Is(err, catalog.ErrNotFound) || (err == nil && !veh.IsPublic()) {
		s.notFound(w, r)
		return
	} else if err != nil {
		s.serverError(w, r, err)
		return
	}
	// Slug desactualizado (cambió el modelo o el año): redirigimos a la URL vigente.
	if r.URL.Path != veh.Path() {
		http.Redirect(w, r, veh.Path(), http.StatusMovedPermanently)
		return
	}

	v, err := s.view(r)
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	// Vendido hace más de N días: sale del sitio pero la URL no se pierde.
	if veh.Status == catalog.StatusSold && veh.SoldAt != nil &&
		time.Since(*veh.SoldAt) > time.Duration(v.Site.SoldDays)*24*time.Hour {
		http.Redirect(w, r, "/autos/"+veh.BrandSlug+"/"+veh.ModelSlug, http.StatusMovedPermanently)
		return
	}

	similar, err := s.Catalog.Search(ctx, catalog.Filter{
		Brand: veh.BrandSlug, ExcludeID: veh.ID, PerPage: 4,
		Statuses: []catalog.Status{catalog.StatusAvailable},
	})
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	if len(similar.Items) < 4 {
		more, err := s.Catalog.Search(ctx, catalog.Filter{
			Body: veh.Body, ExcludeID: veh.ID, PerPage: 8,
			Statuses: []catalog.Status{catalog.StatusAvailable},
		})
		if err != nil {
			s.serverError(w, r, err)
			return
		}
		similar.Items = mergeUnique(similar.Items, more.Items, 4)
	}

	s.publicPhotos(similar.Items)
	if s.Demo != nil {
		veh.Photos = packPhotos(veh.Photos)
	}
	url := s.base(r) + veh.Path()
	images := make([]string, 0, len(veh.Photos))
	for i := range veh.Photos {
		images = append(images, s.absImage(r, &veh.Photos[i], 1600))
	}

	v.Vehicle, v.Similar, v.ShareURL = &veh, similar.Items, url
	v.WhatsAppURL = v.Site.WhatsAppURL(fmt.Sprintf("Hola, me interesa el %s (%s): %s",
		veh.FullTitle(), themes.Money(veh.Price), url))
	v.Meta.Title = fmt.Sprintf("%s · %s · %s", veh.FullTitle(), themes.Money(veh.Price), v.Site.Name)
	v.Meta.Description = seo.Description(fmt.Sprintf("%s, %s, %s, %s. %s",
		veh.FullTitle(), themes.Km(veh.Km), veh.TransmissionLabel(), veh.FuelLabel(), veh.Description))
	v.Meta.Canonical = url
	v.Meta.OGType = "product"
	if len(images) > 0 {
		v.Meta.OGImage = images[0]
	}
	v.Meta.JSONLD = []any{
		seo.Vehicle(veh, v.Site, s.base(r), images),
		seo.Breadcrumbs(s.base(r),
			[2]string{"Autos", "/autos"},
			[2]string{veh.BrandName, "/autos/" + veh.BrandSlug},
			[2]string{veh.ModelName, "/autos/" + veh.BrandSlug + "/" + veh.ModelSlug},
			[2]string{veh.FullTitle(), veh.Path()}),
	}
	s.Theme.Render(w, http.StatusOK, "vehicle", v)
}

func (s *Server) robots(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	if s.Demo != nil {
		// Un demo con datos ficticios no debe aparecer en buscadores.
		_, _ = fmt.Fprint(w, "User-agent: *\nDisallow: /\n")
		return
	}
	// text/plain y host saneado en base(): no hay vector XSS.
	_, _ = fmt.Fprintf(w, "User-agent: *\nDisallow: /admin/\nDisallow: /api/\n\nSitemap: %s/sitemap.xml\n", s.base(r)) //nolint:gosec // G705: ver arriba
}

func (s *Server) sitemap(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	urls := []seo.URL{{Loc: s.base(r) + "/"}, {Loc: s.base(r) + "/autos"}}

	brands, err := s.Catalog.Brands(ctx, true)
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	for _, b := range brands {
		urls = append(urls, seo.URL{Loc: s.base(r) + "/autos/" + b.Slug})
	}

	f := catalog.Filter{Statuses: []catalog.Status{catalog.StatusAvailable, catalog.StatusReserved}, PerPage: 100}
	for f.Page = 1; ; f.Page++ {
		page, err := s.Catalog.Search(ctx, f)
		if err != nil {
			s.serverError(w, r, err)
			return
		}
		for _, v := range page.Items {
			urls = append(urls, seo.URL{Loc: s.base(r) + v.Path(), LastMod: seo.Date(v.UpdatedAt)})
		}
		if !page.HasNext() {
			break
		}
	}

	w.Header().Set("Content-Type", "application/xml; charset=utf-8")
	if err := seo.WriteSitemap(w, urls); err != nil {
		slog.ErrorContext(ctx, "sitemap", "err", err)
	}
}

func (s *Server) notFound(w http.ResponseWriter, r *http.Request) {
	if strings.HasPrefix(r.URL.Path, "/api/") {
		writeError(w, http.StatusNotFound, "Ruta no encontrada")
		return
	}
	v, err := s.view(r)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	v.Status = http.StatusNotFound
	v.Message = "Este auto ya no está disponible o la página no existe."
	v.Meta.Title = "Página no encontrada · " + v.Site.Name
	v.Meta.NoIndex = true
	s.Theme.Render(w, http.StatusNotFound, "error", v)
}

func (s *Server) serverError(w http.ResponseWriter, r *http.Request, err error) {
	slog.ErrorContext(r.Context(), "error interno", "path", r.URL.Path, "err", err)
	v, verr := s.view(r)
	if verr != nil {
		http.Error(w, "Error interno", http.StatusInternalServerError)
		return
	}
	v.Status = http.StatusInternalServerError
	v.Message = "Algo falló de nuestro lado. Intenta de nuevo en unos minutos."
	v.Meta.Title = "Error · " + v.Site.Name
	v.Meta.NoIndex = true
	s.Theme.Render(w, http.StatusInternalServerError, "error", v)
}

// base devuelve la URL pública del sitio. Si no se configuró AUTTO_BASE_URL
// ni AUTTO_DOMAIN (instalación accedida por IP), se deriva del Host de la
// petición; en producción conviene fijarla para no depender de ese encabezado.
func (s *Server) base(r *http.Request) string {
	if s.BaseURL != "" {
		return s.BaseURL
	}
	scheme := "http"
	if r.TLS != nil {
		scheme = "https"
	}
	return scheme + "://" + safeHost(r.Host)
}

// safeHost acepta solo caracteres válidos en un host[:puerto]; cualquier otra
// cosa (inyección por el encabezado Host) se reemplaza por "localhost".
func safeHost(h string) string {
	if h == "" || len(h) > 253 {
		return "localhost"
	}
	for _, c := range h {
		ok := c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' ||
			c == '.' || c == '-' || c == ':' || c == '[' || c == ']'
		if !ok {
			return "localhost"
		}
	}
	return h
}

func (s *Server) filterOptions(brands []catalog.Brand, models []catalog.Model) themes.FilterOptions {
	return themes.FilterOptions{
		Brands: brands, Models: models,
		Bodies: catalog.Bodies, Transmissions: catalog.Transmissions,
		Fuels: catalog.Fuels, Sorts: catalog.Sorts,
	}
}

func (s *Server) absImage(r *http.Request, p *catalog.Photo, w int) string {
	return s.base(r) + s.Storage.URL(media.VariantKey(p.Key, w))
}

func mergeUnique(a, b []catalog.Vehicle, limit int) []catalog.Vehicle {
	seen := make(map[int64]bool, len(a))
	for _, v := range a {
		seen[v.ID] = true
	}
	for _, v := range b {
		if len(a) >= limit {
			break
		}
		if !seen[v.ID] {
			a = append(a, v)
			seen[v.ID] = true
		}
	}
	return a
}

func pluralize(n int, one, many string) string {
	if n == 1 {
		return one
	}
	return many
}

func boolCount(bs ...bool) int {
	n := 0
	for _, b := range bs {
		if b {
			n++
		}
	}
	return n
}
