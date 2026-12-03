package web

import (
	"bytes"
	"html/template"
	"net/http"

	"github.com/chichorivera/autto/internal/catalog"
	"github.com/chichorivera/autto/internal/demo"
	"github.com/chichorivera/autto/internal/themes"
)

// demoSession abre una sesión con el usuario de demo, sin contraseña. Solo
// existe en modo demo; comparte el límite de intentos del login normal.
func (s *Server) demoSession(w http.ResponseWriter, r *http.Request) {
	if !s.loginLimiter.Allow(clientIP(r)) {
		writeError(w, http.StatusTooManyRequests, "Demasiados intentos. Espera un minuto y vuelve a intentar")
		return
	}
	token, user, err := s.Demo.Session(r.Context())
	if err != nil {
		writeErr(w, r, err)
		return
	}
	s.setSessionCookie(w, token)
	writeJSON(w, http.StatusOK, user)
}

// publicPhotos deja en el sitio público solo las fotos del paquete de demo:
// las que suben los visitantes se ven en el panel, pero no se publican.
func (s *Server) publicPhotos(vs []catalog.Vehicle) {
	if s.Demo == nil {
		return
	}
	for i := range vs {
		vs[i].Photos = packPhotos(vs[i].Photos)
	}
}

func packPhotos(in []catalog.Photo) []catalog.Photo {
	out := in[:0:0]
	for _, p := range in {
		if demo.IsPackPhoto(p.Key) {
			out = append(out, p)
		}
	}
	return out
}

var creditsTmpl = template.Must(template.New("credits").Parse(`<ol class="credits">
{{range .}}<li><a href="{{.Source}}" rel="nofollow noopener" target="_blank">{{.Title}}</a> · {{.Author}} · {{if .LicenseURL}}<a href="{{.LicenseURL}}" rel="nofollow noopener" target="_blank">{{.License}}</a>{{else}}{{.License}}{{end}}</li>
{{end}}</ol>`))

// demoCredits lista la autoría y licencia de cada foto del paquete, como
// exigen las licencias Creative Commons.
func (s *Server) demoCredits(w http.ResponseWriter, r *http.Request) {
	v, err := s.view(r)
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	var body bytes.Buffer
	if err := creditsTmpl.Execute(&body, s.Demo.Credits()); err != nil {
		s.serverError(w, r, err)
		return
	}
	v.Page = &themes.Page{
		Title: "Créditos de las fotos",
		Lead: "Este sitio es una demostración de Autto: la automotora, los autos y los precios son ficticios. " +
			"Las fotos son de Wikimedia Commons y se usan según sus licencias libres. Gracias a sus autores.",
		Body: template.HTML(body.String()), //nolint:gosec // G203: generado con html/template, ya escapado
	}
	v.Meta.Title = v.Page.Title + " · " + v.Site.Name
	v.Meta.NoIndex = true
	s.Theme.Render(w, http.StatusOK, "page", v)
}
