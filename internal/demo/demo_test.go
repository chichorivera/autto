package demo

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"image"
	"image/color"
	"image/jpeg"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/chichorivera/autto/internal/auth"
	"github.com/chichorivera/autto/internal/catalog"
	"github.com/chichorivera/autto/internal/db"
	"github.com/chichorivera/autto/internal/media"
	"github.com/chichorivera/autto/internal/settings"
)

var now = time.Date(2026, 12, 3, 12, 0, 0, 0, time.UTC)

// testPack arma un paquete chico en disco, con fotos reales (JPG de 32×24).
func testPack(t *testing.T) *Pack {
	t.Helper()
	dir := t.TempDir()
	photo := func(file string) Photo {
		path := filepath.Join(dir, file)
		if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
			t.Fatal(err)
		}
		img := image.NewRGBA(image.Rect(0, 0, 32, 24))
		for i := range img.Pix {
			img.Pix[i] = 200
		}
		img.Set(1, 1, color.Black)
		f, err := os.Create(path)
		if err != nil {
			t.Fatal(err)
		}
		if err := jpeg.Encode(f, img, nil); err != nil {
			t.Fatal(err)
		}
		_ = f.Close()
		return Photo{File: file, Width: 32, Height: 24, Credit: Credit{Title: file, Author: "Autora", License: "CC BY-SA 4.0"}}
	}
	versions := []Version{
		{Name: "XLi 2.0 CVT", EngineCC: 1987, Fuel: "bencina", Transmission: "automatica", Drivetrain: "4x2", Factor: 1},
		{Name: "SR 2.4 4x4", EngineCC: 2393, Fuel: "diesel", Transmission: "manual", Drivetrain: "4x4", Factor: 1.2},
	}
	p := Pack{
		Format: PackFormat,
		Dealer: Dealer{Name: "Autos de Prueba", Tagline: "Usados", BrandColor: "#0E7C66"},
		Models: []Model{
			{
				Brand: "toyota", Model: "rav4", BrandName: "Toyota", ModelName: "RAV4", Body: "suv", Doors: 5,
				Years: [2]int{2019, 2025}, Price: 29_990_000, Weight: 3, Versions: versions,
				Sets: []Set{{ID: "toyota-rav4-1", Color: "Gris", Photos: []Photo{photo("photos/toyota-rav4/1-1.jpg"), photo("photos/toyota-rav4/1-2.jpg")}}},
			},
			{
				Brand: "toyota", Model: "hilux", BrandName: "Toyota", ModelName: "Hilux", Body: "camioneta", Doors: 4,
				Years: [2]int{2016, 2025}, Price: 27_990_000, Weight: 1, Versions: versions,
				Sets: []Set{{ID: "toyota-hilux-1", Color: "Blanco", Photos: []Photo{photo("photos/toyota-hilux/1-1.jpg")}}},
			},
			// Una marca que no está en la semilla: el cargador debe crearla.
			{
				Brand: "lynk-co", Model: "01", BrandName: "Lynk & Co", ModelName: "01", Body: "suv", Doors: 5,
				Years: [2]int{2022, 2025}, Price: 31_990_000, Weight: 1, Versions: versions,
				Sets: []Set{{ID: "lynk-co-01-1", Color: "Azul", Photos: []Photo{photo("photos/lynk-co-01/1-1.jpg")}}},
			},
		},
		Minimal: []string{"toyota-rav4-1", "toyota-hilux-1", "lynk-co-01-1"},
	}
	raw, _ := json.Marshal(p)
	if err := os.WriteFile(filepath.Join(dir, "pack.json"), raw, 0o600); err != nil {
		t.Fatal(err)
	}
	loaded, err := LoadPack(dir)
	if err != nil {
		t.Fatal(err)
	}
	return loaded
}

func TestGenerateWide(t *testing.T) {
	p := testPack(t)
	plan := Generate(p, ProfileWide, now)
	if len(plan) != WideCount {
		t.Fatalf("perfil amplio: %d autos, quiero %d", len(plan), WideCount)
	}
	plate := regexp.MustCompile(`^[BCDFGHJKLPRSTVWXYZ]{4}\d{2}$`)
	counts := map[catalog.Status]int{}
	perModel := map[string]int{}
	featured := 0
	for _, pl := range plan {
		v := pl.Vehicle
		v.BrandID, v.ModelID = 1, 1
		if err := v.Validate(); err != nil {
			t.Fatalf("auto inválido %+v: %v", v, err)
		}
		if !plate.MatchString(v.Plate) {
			t.Errorf("patente %q no tiene formato chileno", v.Plate)
		}
		if v.Price < 3_990_000 || v.Price%10_000 != 0 || (v.Price+10_000)%100_000 != 0 {
			t.Errorf("precio %d no termina en …90.000", v.Price)
		}
		if age := now.Year() - v.Year; v.Km < age*10_000 {
			t.Errorf("%d km es poco para un auto de %d años", v.Km, age)
		}
		if pl.PublishedAt.After(now) || (pl.SoldAt != nil && (pl.SoldAt.After(now) || pl.SoldAt.Before(pl.PublishedAt))) {
			t.Errorf("fechas incoherentes: publicado %v, vendido %v", pl.PublishedAt, pl.SoldAt)
		}
		if (v.Status == catalog.StatusSold) != (pl.SoldAt != nil) {
			t.Errorf("estado %s con fecha de venta %v", v.Status, pl.SoldAt)
		}
		counts[v.Status]++
		perModel[pl.ModelSlug]++
		if v.Featured {
			featured++
		}
	}
	for _, s := range []catalog.Status{catalog.StatusAvailable, catalog.StatusReserved, catalog.StatusSold, catalog.StatusDraft} {
		if counts[s] == 0 {
			t.Errorf("no hay autos en estado %s: %v", s, counts)
		}
	}
	if counts[catalog.StatusAvailable] < WideCount*7/10 {
		t.Errorf("muy pocos disponibles: %v", counts)
	}
	if featured == 0 || featured > 8 {
		t.Errorf("destacados = %d, quiero entre 1 y 8", featured)
	}
	// Pesos 3:1:1 → 144/48/48.
	if perModel["rav4"] != 144 || perModel["hilux"] != 48 {
		t.Errorf("reparto por peso incorrecto: %v", perModel)
	}
}

func TestGenerateIsDeterministic(t *testing.T) {
	p := testPack(t)
	a, b := Generate(p, ProfileWide, now), Generate(p, ProfileWide, now)
	for i := range a {
		if a[i].Vehicle.Plate != b[i].Vehicle.Plate || a[i].Vehicle.Price != b[i].Vehicle.Price {
			t.Fatalf("la generación no es determinista en el auto %d", i)
		}
	}
}

func TestGenerateMinimal(t *testing.T) {
	plan := Generate(testPack(t), ProfileMinimal, now)
	if len(plan) != 3 {
		t.Fatalf("perfil mínimo: %d autos, quiero 3", len(plan))
	}
	if plan[0].ModelSlug != "rav4" || plan[0].Vehicle.Color != "Gris" {
		t.Errorf("el perfil mínimo debe respetar el orden y el color de los sets: %+v", plan[0])
	}
}

func TestAllocate(t *testing.T) {
	got := allocate([]Model{{Weight: 1}, {Weight: 1}, {Weight: 1}}, 10)
	if got[0]+got[1]+got[2] != 10 || got[0] != 4 {
		t.Errorf("allocate = %v", got)
	}
}

func TestParseProfile(t *testing.T) {
	for in, want := range map[string]Profile{"": ProfileWide, "true": ProfileWide, "Minimo": ProfileMinimal, "amplio": ProfileWide} {
		if got, err := ParseProfile(in); err != nil || got != want {
			t.Errorf("ParseProfile(%q) = %q, %v", in, got, err)
		}
	}
	if _, err := ParseProfile("gigante"); err == nil {
		t.Error("un perfil desconocido debe fallar")
	}
}

func TestLoadPackRejectsBrokenPacks(t *testing.T) {
	dir := t.TempDir()
	write := func(v any) {
		raw, _ := json.Marshal(v)
		_ = os.WriteFile(filepath.Join(dir, "pack.json"), raw, 0o600)
	}
	write(map[string]any{"format": 99})
	if _, err := LoadPack(dir); err == nil {
		t.Error("un formato desconocido debe fallar")
	}
	write(Pack{Format: PackFormat, Models: []Model{{Brand: "x", Model: "y", BrandName: "X", ModelName: "Y", Price: 1, Years: [2]int{2020, 2021}, Versions: []Version{{}}, Sets: []Set{{ID: "a", Photos: []Photo{{}}}}}}, Minimal: []string{"b"}})
	if _, err := LoadPack(dir); err == nil {
		t.Error("un perfil mínimo con sets inexistentes debe fallar")
	}
}

func TestSeederLoadAndReset(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	conn, err := db.Open(ctx, filepath.Join(dir, "autto.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	storage := media.NewLocalStorage(filepath.Join(dir, "storage"), "/media")
	s := &Seeder{
		DB: conn, Catalog: catalog.NewStore(conn), Settings: settings.NewStore(conn),
		Auth: auth.NewService(conn), Media: &media.Processor{Storage: storage},
	}
	p := testPack(t)

	// Un auto «real» previo, con una foto subida: el demo debe reemplazarlo.
	brand, _ := s.Catalog.BrandBySlug(ctx, "kia")
	model, _ := s.Catalog.ModelBySlug(ctx, brand.ID, "rio")
	old := catalog.Vehicle{
		BrandID: brand.ID, ModelID: model.ID, Year: 2020, Price: 9_990_000, Status: catalog.StatusAvailable,
		Fuel: "bencina", Transmission: "manual", Body: "hatchback", Drivetrain: "4x2",
	}
	if err := s.Catalog.Create(ctx, &old); err != nil {
		t.Fatal(err)
	}
	upload := catalog.Photo{VehicleID: old.ID, Key: "v/1/subida", Width: 10, Height: 10}
	if err := storage.Put(ctx, media.VariantKey(upload.Key, 400), strings.NewReader("x")); err != nil {
		t.Fatal(err)
	}
	if err := s.Catalog.AddPhoto(ctx, &upload); err != nil {
		t.Fatal(err)
	}

	st, err := s.Load(ctx, p, ProfileMinimal, now)
	if err != nil {
		t.Fatal(err)
	}
	if st.Vehicles != 3 || st.Photos != 4 || st.Processed != 4 {
		t.Errorf("stats = %+v", st)
	}
	all := []catalog.Status{catalog.StatusDraft, catalog.StatusAvailable, catalog.StatusReserved, catalog.StatusSold}
	if prev, _ := s.Catalog.Search(ctx, catalog.Filter{Brand: "kia", Statuses: all}); prev.Total != 0 {
		t.Error("el auto previo debió borrarse")
	}
	if ok, _ := storage.Exists(ctx, media.VariantKey(upload.Key, 400)); ok {
		t.Error("la foto subida debió borrarse del storage")
	}
	page, err := s.Catalog.Search(ctx, catalog.Filter{Statuses: []catalog.Status{catalog.StatusAvailable, catalog.StatusReserved, catalog.StatusSold}})
	if err != nil {
		t.Fatal(err)
	}
	if page.Total != 3 {
		t.Fatalf("hay %d autos, quiero 3", page.Total)
	}
	for _, v := range page.Items {
		if len(v.Photos) == 0 || !IsPackPhoto(v.Photos[0].Key) {
			t.Errorf("%s sin fotos del paquete: %+v", v.FullTitle(), v.Photos)
		}
		if v.PublishedAt == nil || v.PublishedAt.After(time.Now()) {
			t.Errorf("%s con fecha de publicación %v", v.FullTitle(), v.PublishedAt)
		}
	}
	site, _ := s.Settings.Site(ctx)
	if site.Name != "Autos de Prueba" || site.WhatsApp != "" || !site.SetupDone {
		t.Errorf("ajustes del demo = %+v", site)
	}
	if u, err := s.Auth.UserByEmail(ctx, UserEmail); err != nil || u.Role != auth.RoleSeller {
		t.Errorf("usuario demo = %+v, %v", u, err)
	}

	// Segundo reinicio: no reprocesa fotos ni duplica autos ni usuarios.
	st, err = s.Load(ctx, p, ProfileMinimal, now)
	if err != nil {
		t.Fatal(err)
	}
	if st.Processed != 0 {
		t.Errorf("el reinicio reprocesó %d fotos", st.Processed)
	}
	counts, _ := s.Catalog.StatusCounts(ctx)
	total := 0
	for _, n := range counts {
		total += n
	}
	if total != 3 {
		t.Errorf("tras reiniciar hay %d autos, quiero 3", total)
	}
	users, _ := s.Auth.Users(ctx)
	if len(users) != 1 {
		t.Errorf("hay %d usuarios, quiero 1", len(users))
	}

	// El perfil amplio reutiliza sets de fotos entre autos: la base debe aceptarlo.
	if st, err = s.Load(ctx, p, ProfileWide, now); err != nil || st.Vehicles != WideCount {
		t.Fatalf("perfil amplio: %+v, %v", st, err)
	}

	// Las fotos subidas siguen con clave única.
	dup := catalog.Photo{VehicleID: 1, Key: "v/1/unica", Width: 1, Height: 1}
	if err := s.Catalog.AddPhoto(ctx, &dup); err != nil {
		t.Fatal(err)
	}
	dup.ID = 0
	if err := s.Catalog.AddPhoto(ctx, &dup); err == nil {
		t.Error("una clave de foto subida repetida debe rechazarse")
	}
}

func tarGz(t *testing.T, files map[string]string) *bytes.Buffer {
	t.Helper()
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	for name, body := range files {
		if err := tw.WriteHeader(&tar.Header{Name: name, Mode: 0o600, Size: int64(len(body)), Typeflag: tar.TypeReg}); err != nil {
			t.Fatal(err)
		}
		_, _ = tw.Write([]byte(body))
	}
	_ = tw.Close()
	_ = gz.Close()
	return &buf
}

func TestExtract(t *testing.T) {
	dest := filepath.Join(t.TempDir(), "pack")
	if err := extract(tarGz(t, map[string]string{"autto-demo-main/pack.json": "{}"}), dest); err != nil {
		t.Fatal(err)
	}
	if dir, err := FindPack(dest); err != nil || filepath.Base(dir) != "autto-demo-main" {
		t.Errorf("FindPack = %q, %v", dir, err)
	}
	if err := extract(tarGz(t, map[string]string{"../fuera.txt": "x"}), dest); err == nil {
		t.Error("una ruta que sale de la carpeta debe rechazarse")
	}
	if _, err := FindPack(t.TempDir()); err == nil {
		t.Error("FindPack en una carpeta vacía debe fallar")
	}
}
