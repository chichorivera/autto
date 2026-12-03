package web_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"image"
	"image/png"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/chichorivera/autto/internal/demo"
	"github.com/chichorivera/autto/internal/web"
)

// writeDemoPack crea un paquete mínimo de un modelo y una foto.
func writeDemoPack(t *testing.T) *demo.Pack {
	t.Helper()
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "photos", "toyota-rav4"), 0o750); err != nil {
		t.Fatal(err)
	}
	f, err := os.Create(filepath.Join(dir, "photos", "toyota-rav4", "1-1.png"))
	if err != nil {
		t.Fatal(err)
	}
	_ = png.Encode(f, image.NewRGBA(image.Rect(0, 0, 40, 30)))
	_ = f.Close()
	pack := demo.Pack{
		Format: demo.PackFormat,
		Dealer: demo.Dealer{Name: "Autos Demo", Tagline: "Usados", BrandColor: "#0E7C66"},
		Models: []demo.Model{{
			Brand: "toyota", Model: "rav4", BrandName: "Toyota", ModelName: "RAV4", Body: "suv", Doors: 5,
			Years: [2]int{2020, 2024}, Price: 29_990_000, Weight: 1,
			Versions: []demo.Version{{Name: "XLE", EngineCC: 1987, Fuel: "bencina", Transmission: "automatica", Drivetrain: "awd", Factor: 1}},
			Sets: []demo.Set{{ID: "toyota-rav4-1", Color: "Gris", Photos: []demo.Photo{{
				File: "photos/toyota-rav4/1-1.png", Width: 40, Height: 30,
				Credit: demo.Credit{Title: "RAV4 <frente>", Author: "Autora", License: "CC BY-SA 4.0", Source: "https://commons.wikimedia.org/wiki/File:X.jpg"},
			}}}},
		}},
		Minimal: []string{"toyota-rav4-1", "toyota-rav4-1", "toyota-rav4-1"},
	}
	raw, _ := json.Marshal(pack)
	if err := os.WriteFile(filepath.Join(dir, "pack.json"), raw, 0o600); err != nil {
		t.Fatal(err)
	}
	p, err := demo.LoadPack(dir)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func TestDemoMode(t *testing.T) {
	pack := writeDemoPack(t)
	var rt *demo.Runtime
	c := newServerWith(t, func(d *web.Deps, conn *sql.DB) {
		rt = &demo.Runtime{Pack: pack, Profile: demo.ProfileMinimal, Seeder: &demo.Seeder{
			DB: conn, Catalog: d.Catalog, Settings: d.Settings, Auth: d.Auth, Media: d.Media,
		}}
		d.Demo = rt
	})
	if err := rt.Reset(context.Background()); err != nil {
		t.Fatal(err)
	}

	// El sitio muestra el aviso, no se indexa y enlaza a los créditos.
	res, home := c.do("GET", "/", "", nil)
	if res.StatusCode != http.StatusOK || !strings.Contains(home, "Sitio de demostración de Autto") ||
		!strings.Contains(home, `content="noindex, nofollow"`) {
		t.Fatalf("home en modo demo sin aviso o indexable (%d)", res.StatusCode)
	}
	if !strings.Contains(home, "https://wa.me/?text=") {
		t.Error("sin número, WhatsApp debe abrir con el mensaje y sin destinatario")
	}
	if _, robots := c.do("GET", "/robots.txt", "", nil); !strings.Contains(robots, "Disallow: /\n") {
		t.Errorf("robots.txt del demo = %q", robots)
	}
	res, credits := c.do("GET", "/demo/creditos", "", nil)
	if res.StatusCode != http.StatusOK || !strings.Contains(credits, "RAV4 &lt;frente&gt;") || !strings.Contains(credits, "CC BY-SA 4.0") {
		t.Fatalf("créditos (%d) sin la foto o sin escapar", res.StatusCode)
	}

	// Acceso directo al panel, como vendedor.
	var setup map[string]bool
	c.json("GET", "/api/setup", nil, &setup)
	if !setup["demo"] || setup["needed"] {
		t.Errorf("/api/setup en demo = %v", setup)
	}
	var user struct{ Role string }
	if code := c.json("POST", "/api/demo/session", map[string]any{}, &user); code != http.StatusOK || user.Role != "vendedor" {
		t.Fatalf("sesión demo = %d %+v", code, user)
	}
	var me struct {
		Demo *struct{ NextReset string } `json:"demo"`
	}
	c.json("GET", "/api/admin/me", nil, &me)
	if me.Demo == nil {
		t.Error("/me debe informar el modo demo")
	}
	if code := c.json("GET", "/api/admin/settings", nil, nil); code != http.StatusForbidden {
		t.Errorf("el visitante no debe ver los ajustes: %d", code)
	}

	// Una foto subida por un visitante se ve en el panel pero no en el sitio.
	var list struct {
		Items []struct {
			ID   int64  `json:"id"`
			Path string `json:"path"`
		} `json:"items"`
	}
	c.json("GET", "/api/admin/vehicles?estado=disponible", nil, &list)
	if len(list.Items) == 0 {
		t.Fatal("el demo no cargó autos disponibles")
	}
	id := list.Items[0].ID
	if code := uploadPNG(c, id); code != http.StatusCreated {
		t.Fatalf("subir foto = %d", code)
	}
	var veh struct {
		Photos []struct{ Key string } `json:"photos"`
		Slug   string                 `json:"slug"`
	}
	c.json("GET", "/api/admin/vehicles/"+itoa(id), nil, &veh)
	if len(veh.Photos) != 2 {
		t.Fatalf("el panel debe ver 2 fotos, ve %d", len(veh.Photos))
	}
	_, page := c.do("GET", "/auto/"+veh.Slug+"-"+itoa(id), "", nil)
	if strings.Contains(page, veh.Photos[1].Key) {
		t.Error("la foto subida por un visitante no debe publicarse")
	}
	if !strings.Contains(page, veh.Photos[0].Key) {
		t.Error("la foto del paquete debe publicarse")
	}

	// Borrar un auto no borra las fotos compartidas del paquete.
	if code := c.json("DELETE", "/api/admin/vehicles/"+itoa(id), nil, nil); code != http.StatusNoContent {
		t.Fatalf("borrar = %d", code)
	}
	if res, _ := c.do("GET", "/media/"+veh.Photos[0].Key+"-400.webp", "", nil); res.StatusCode != http.StatusOK {
		t.Errorf("la foto del paquete desapareció tras borrar un auto: %d", res.StatusCode)
	}
}
