package web_test

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"image"
	"image/png"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/chichorivera/autto/internal/auth"
	"github.com/chichorivera/autto/internal/catalog"
	"github.com/chichorivera/autto/internal/db"
	"github.com/chichorivera/autto/internal/media"
	"github.com/chichorivera/autto/internal/settings"
	"github.com/chichorivera/autto/internal/themes"
	"github.com/chichorivera/autto/internal/web"
	themefs "github.com/chichorivera/autto/themes"
)

// client es un navegador mínimo: guarda cookies, envía Origin (CSRF) y no sigue redirecciones.
type client struct {
	t    *testing.T
	base string
	http *http.Client
}

func newServer(t *testing.T) *client {
	t.Helper()
	return newServerWith(t, nil)
}

// newServerWith permite ajustar las dependencias antes de crear el servidor.
func newServerWith(t *testing.T, tweak func(d *web.Deps, conn *sql.DB)) *client {
	t.Helper()
	ctx := context.Background()
	dir := t.TempDir()
	conn, err := db.Open(ctx, filepath.Join(dir, "autto.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })

	storage := media.NewLocalStorage(filepath.Join(dir, "storage"), "/media")
	renderer, err := themes.NewRenderer(storage.URL, false, themefs.Default())
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(nil)
	t.Cleanup(srv.Close)
	deps := web.Deps{
		Catalog: catalog.NewStore(conn), Auth: auth.NewService(conn), Settings: settings.NewStore(conn),
		Media: &media.Processor{Storage: storage}, Storage: storage, Theme: renderer,
		BaseURL: srv.URL, Version: "test",
	}
	if tweak != nil {
		tweak(&deps, conn)
	}
	srv.Config.Handler = web.New(deps).Routes()

	jar, _ := cookiejar.New(nil)
	return &client{t: t, base: srv.URL, http: &http.Client{
		Jar:           jar,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}}
}

func (c *client) do(method, path, contentType string, body io.Reader) (*http.Response, string) {
	c.t.Helper()
	req, _ := http.NewRequestWithContext(context.Background(), method, c.base+path, body)
	req.Header.Set("Origin", c.base)
	req.Header.Set("Sec-Fetch-Site", "same-origin")
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	res, err := c.http.Do(req)
	if err != nil {
		c.t.Fatal(err)
	}
	defer res.Body.Close()
	b, _ := io.ReadAll(res.Body)
	return res, string(b)
}

func (c *client) json(method, path string, in, out any) int {
	c.t.Helper()
	var body io.Reader
	if in != nil {
		b, _ := json.Marshal(in)
		body = bytes.NewReader(b)
	}
	res, text := c.do(method, path, "application/json", body)
	if out != nil && res.StatusCode < 300 {
		if err := json.Unmarshal([]byte(text), out); err != nil {
			c.t.Fatalf("%s %s: respuesta no es JSON: %s", method, path, text)
		}
	}
	return res.StatusCode
}

func TestEndToEnd(t *testing.T) {
	c := newServer(t)

	// Sin sesión, la API rechaza.
	if code := c.json("GET", "/api/admin/me", nil, nil); code != http.StatusUnauthorized {
		t.Fatalf("me sin sesión = %d", code)
	}

	// Asistente de primera ejecución: crea admin e inicia sesión.
	setup := map[string]string{"name": "Ana", "email": "ana@autos.cl", "password": "clave-segura-1", "siteName": "Autos Test", "whatsapp": "+56 9 1111 2222"}
	if code := c.json("POST", "/api/setup", setup, nil); code != http.StatusCreated {
		t.Fatalf("setup = %d", code)
	}
	if code := c.json("POST", "/api/setup", setup, nil); code != http.StatusConflict {
		t.Errorf("un segundo setup debe rechazarse, dio %d", code)
	}

	// Crear un vehículo.
	var brands []catalog.Brand
	c.json("GET", "/api/admin/brands", nil, &brands)
	var toyota catalog.Brand
	for _, b := range brands {
		if b.Slug == "toyota" {
			toyota = b
		}
	}
	var models []catalog.Model
	c.json("GET", "/api/admin/brands/"+itoa(toyota.ID)+"/models", nil, &models)
	var rav4 catalog.Model
	for _, m := range models {
		if m.Slug == "rav4" {
			rav4 = m
		}
	}

	in := map[string]any{
		"brandId": toyota.ID, "modelId": rav4.ID, "version": "XLE", "year": 2021, "km": 48200,
		"price": 21990000, "fuel": "bencina", "transmission": "automatica", "body": "suv",
		"drivetrain": "awd", "doors": 5, "plateVisibility": "oculta", "status": "disponible", "equipment": []string{"Cámara"},
	}
	var v catalog.Vehicle
	if code := c.json("POST", "/api/admin/vehicles", in, &v); code != http.StatusCreated {
		t.Fatalf("crear vehículo = %d", code)
	}

	// Errores de validación llegan por campo.
	bad := map[string]any{"brandId": toyota.ID, "modelId": rav4.ID, "year": 1900, "status": "disponible"}
	res, text := c.do("POST", "/api/admin/vehicles", "application/json", strings.NewReader(mustJSON(bad)))
	if res.StatusCode != http.StatusUnprocessableEntity || !strings.Contains(text, `"year"`) {
		t.Errorf("validación = %d %s", res.StatusCode, text)
	}

	// Subir una foto.
	if code := uploadPNG(c, v.ID); code != http.StatusCreated {
		t.Fatalf("subir foto = %d", code)
	}

	// Sitio público.
	checks := []struct {
		path     string
		status   int
		contains string
	}{
		{"/", 200, "Autos Test"},
		{"/autos", 200, "Toyota RAV4"},
		{"/autos/toyota/rav4", 200, "Toyota RAV4 usados"},
		{v.Path(), 200, `"@type":"Car"`},
		{v.Path(), 200, "wa.me/56911112222"},
		{"/auto/slug-viejo-" + itoa(v.ID), 301, ""},
		{"/autos?marca=toyota", 302, ""},
		{"/autos/ferrari", 404, "No encontramos"},
		{"/sitemap.xml", 200, v.Path()},
		{"/robots.txt", 200, "Sitemap:"},
	}
	for _, ch := range checks {
		res, body := c.do("GET", ch.path, "", nil)
		if res.StatusCode != ch.status {
			t.Errorf("GET %s = %d, quiero %d", ch.path, res.StatusCode, ch.status)
		}
		if ch.contains != "" && !strings.Contains(body, ch.contains) {
			t.Errorf("GET %s no contiene %q", ch.path, ch.contains)
		}
	}

	// CSRF: una petición mutante desde otro origen se rechaza.
	req, _ := http.NewRequestWithContext(context.Background(), "DELETE", c.base+"/api/admin/vehicles/"+itoa(v.ID), nil)
	req.Header.Set("Sec-Fetch-Site", "cross-site")
	res, err := c.http.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	_ = res.Body.Close()
	if res.StatusCode != http.StatusForbidden {
		t.Errorf("DELETE cross-site = %d, quiero 403", res.StatusCode)
	}

	// Borrador: deja de verse en el sitio.
	in["status"] = "borrador"
	c.json("PUT", "/api/admin/vehicles/"+itoa(v.ID), in, nil)
	if res, _ := c.do("GET", v.Path(), "", nil); res.StatusCode != http.StatusNotFound {
		t.Errorf("un borrador debe dar 404 en el sitio, dio %d", res.StatusCode)
	}
}

// uploadPNG sube una foto de 900×600 al vehículo id y devuelve el código HTTP.
func uploadPNG(c *client, id int64) int {
	c.t.Helper()
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	fw, _ := mw.CreateFormFile("files", "auto.png")
	_ = png.Encode(fw, image.NewRGBA(image.Rect(0, 0, 900, 600)))
	_ = mw.Close()
	res, _ := c.do("POST", "/api/admin/vehicles/"+itoa(id)+"/photos", mw.FormDataContentType(), &buf)
	return res.StatusCode
}

func itoa(n int64) string { b, _ := json.Marshal(n); return string(b) }

func mustJSON(v any) string { b, _ := json.Marshal(v); return string(b) }
