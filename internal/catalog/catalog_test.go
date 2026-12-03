package catalog_test

import (
	"context"
	"errors"
	"net/url"
	"path/filepath"
	"testing"

	"github.com/chichorivera/autto/internal/catalog"
	"github.com/chichorivera/autto/internal/db"
)

func TestSlugify(t *testing.T) {
	cases := map[string]string{
		"Citroën C4 Cactus":     "citroen-c4-cactus",
		"  Mercedes-Benz GLA  ": "mercedes-benz-gla",
		"Ñandú 4x4 (2021)":      "nandu-4x4-2021",
		"---":                   "",
		"Corolla   Cross":       "corolla-cross",
	}
	for in, want := range cases {
		if got := catalog.Slugify(in); got != want {
			t.Errorf("Slugify(%q) = %q, quiero %q", in, got, want)
		}
	}
}

func TestParseFilterAndPath(t *testing.T) {
	q, _ := url.ParseQuery("marca=Toyota&modelo=rav4&precio_max=15.000.000&carroceria=suv&combustible=nuclear&orden=precio-asc&pagina=2")
	f := catalog.ParseFilter(q)

	if f.Brand != "toyota" || f.Model != "rav4" {
		t.Fatalf("marca/modelo = %q/%q", f.Brand, f.Model)
	}
	if f.PriceMax != 15_000_000 {
		t.Errorf("PriceMax = %d, se esperaba aceptar separadores de miles", f.PriceMax)
	}
	if f.Fuel != "" {
		t.Errorf("Fuel = %q, un valor desconocido debe ignorarse", f.Fuel)
	}
	if got, want := f.Path(), "/autos/toyota/rav4?carroceria=suv&orden=precio-asc&pagina=2&precio_max=15000000"; got != want {
		t.Errorf("Path() = %q, quiero %q", got, want)
	}
	if got := f.ActiveCount(); got != 4 {
		t.Errorf("ActiveCount() = %d, quiero 4", got)
	}
}

func TestPublicPlate(t *testing.T) {
	cases := []struct{ vis, want string }{
		{"oculta", ""}, {"parcial", "AB••12"}, {"visible", "ABCD12"},
	}
	for _, c := range cases {
		v := catalog.Vehicle{Plate: "ab cd12", PlateVisibility: c.vis}
		if got := v.PublicPlate(); got != c.want {
			t.Errorf("PublicPlate(%s) = %q, quiero %q", c.vis, got, c.want)
		}
	}
}

// ---------------------------------------------------------------------------
// Store contra una SQLite real en un directorio temporal.

func newStore(t *testing.T) *catalog.Store {
	t.Helper()
	conn, err := db.Open(context.Background(), filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	return catalog.NewStore(conn)
}

func brandModel(t *testing.T, s *catalog.Store, brand, model string) (int64, int64) {
	t.Helper()
	ctx := context.Background()
	b, err := s.BrandBySlug(ctx, brand)
	if err != nil {
		t.Fatalf("marca %s: %v", brand, err)
	}
	m, err := s.ModelBySlug(ctx, b.ID, model)
	if err != nil {
		t.Fatalf("modelo %s: %v", model, err)
	}
	return b.ID, m.ID
}

func newVehicle(t *testing.T, s *catalog.Store, brand, model string, price int64, status catalog.Status) catalog.Vehicle {
	t.Helper()
	b, m := brandModel(t, s, brand, model)
	v := catalog.Vehicle{
		BrandID: b, ModelID: m, Year: 2021, Km: 40000, Price: price,
		Fuel: "bencina", Transmission: "automatica", Body: "suv", Drivetrain: "4x2", Status: status,
	}
	if err := s.Create(context.Background(), &v); err != nil {
		t.Fatalf("crear: %v", err)
	}
	return v
}

func TestStoreCreateValidates(t *testing.T) {
	s := newStore(t)
	b, _ := brandModel(t, s, "toyota", "rav4")
	_, otherModel := brandModel(t, s, "kia", "rio")

	v := catalog.Vehicle{
		BrandID: b, ModelID: otherModel, Year: 2020, Fuel: "bencina",
		Transmission: "manual", Body: "sedan", Drivetrain: "4x2",
	}
	err := s.Create(context.Background(), &v)
	var verr catalog.ValidationError
	if !errors.As(err, &verr) || verr["modelId"] == "" {
		t.Fatalf("se esperaba error de modelo que no pertenece a la marca, obtuve %v", err)
	}

	v = catalog.Vehicle{BrandID: b, ModelID: otherModel, Year: 1900, Status: catalog.StatusAvailable}
	err = s.Create(context.Background(), &v)
	if !errors.As(err, &verr) || verr["year"] == "" || verr["price"] == "" || verr["fuel"] == "" {
		t.Fatalf("se esperaban errores de año, precio y combustible, obtuve %v", err)
	}
}

func TestStoreStatusDatesAndSearch(t *testing.T) {
	ctx := context.Background()
	s := newStore(t)

	draft := newVehicle(t, s, "toyota", "rav4", 0, catalog.StatusDraft)
	if draft.PublishedAt != nil {
		t.Error("un borrador no debe tener fecha de publicación")
	}
	cheap := newVehicle(t, s, "kia", "rio", 8_000_000, catalog.StatusAvailable)
	pricey := newVehicle(t, s, "toyota", "rav4", 22_000_000, catalog.StatusAvailable)
	if cheap.PublishedAt == nil || cheap.Slug != "kia-rio-2021" {
		t.Errorf("publicado: PublishedAt=%v slug=%q", cheap.PublishedAt, cheap.Slug)
	}

	// Marcar como vendido fija sold_at; volver a disponible la limpia.
	pricey.Status = catalog.StatusSold
	if err := s.Update(ctx, &pricey); err != nil {
		t.Fatal(err)
	}
	got, _ := s.Get(ctx, pricey.ID)
	if got.SoldAt == nil {
		t.Fatal("vendido sin sold_at")
	}

	// Público: el borrador no aparece; el vendido reciente sí, pero al final.
	page, err := s.Search(ctx, catalog.Filter{IncludeSoldDays: 7, Sort: catalog.SortPriceDesc})
	if err != nil {
		t.Fatal(err)
	}
	if page.Total != 2 || page.Items[0].ID != cheap.ID || page.Items[1].ID != pricey.ID {
		t.Fatalf("orden/total inesperado: total=%d items=%v", page.Total, ids(page.Items))
	}

	// Con 0 días de gracia el vendido desaparece del listado.
	page, _ = s.Search(ctx, catalog.Filter{IncludeSoldDays: 0})
	if page.Total != 1 {
		t.Errorf("con 0 días de gracia total=%d, quiero 1", page.Total)
	}

	// Filtros combinados.
	page, _ = s.Search(ctx, catalog.Filter{Brand: "kia", PriceMax: 9_000_000, IncludeSoldDays: 7})
	if page.Total != 1 || page.Items[0].ID != cheap.ID {
		t.Errorf("filtro marca+precio: %v", ids(page.Items))
	}

	pricey.Status = catalog.StatusAvailable
	if err := s.Update(ctx, &pricey); err != nil {
		t.Fatal(err)
	}
	got, _ = s.Get(ctx, pricey.ID)
	if got.SoldAt != nil {
		t.Error("al volver a disponible sold_at debe limpiarse")
	}
}

func TestStorePhotosAndDuplicate(t *testing.T) {
	ctx := context.Background()
	s := newStore(t)
	v := newVehicle(t, s, "toyota", "rav4", 10_000_000, catalog.StatusAvailable)

	var photos []catalog.Photo
	for _, key := range []string{"v/1/a", "v/1/b", "v/1/c"} {
		p := catalog.Photo{VehicleID: v.ID, Key: key, Width: 1600, Height: 1200}
		if err := s.AddPhoto(ctx, &p); err != nil {
			t.Fatal(err)
		}
		photos = append(photos, p)
	}
	if photos[2].Position != 2 {
		t.Fatalf("posición = %d, quiero 2", photos[2].Position)
	}

	if err := s.ReorderPhotos(ctx, v.ID, []int64{photos[2].ID, photos[0].ID, photos[1].ID}); err != nil {
		t.Fatal(err)
	}
	got, _ := s.Get(ctx, v.ID)
	if got.Cover().Key != "v/1/c" {
		t.Errorf("portada = %s, quiero v/1/c", got.Cover().Key)
	}

	if _, err := s.DeletePhoto(ctx, v.ID, photos[2].ID); err != nil {
		t.Fatal(err)
	}
	got, _ = s.Get(ctx, v.ID)
	if len(got.Photos) != 2 || got.Photos[0].Position != 0 || got.Photos[0].Key != "v/1/a" {
		t.Errorf("tras borrar la portada las posiciones deben compactarse: %+v", got.Photos)
	}

	dup, err := s.Duplicate(ctx, v.ID)
	if err != nil {
		t.Fatal(err)
	}
	if dup.ID == v.ID || dup.Status != catalog.StatusDraft || len(dup.Photos) != 0 {
		t.Errorf("duplicado inesperado: %+v", dup)
	}

	deleted, err := s.Delete(ctx, v.ID)
	if err != nil || len(deleted) != 2 {
		t.Fatalf("Delete devolvió %d fotos, err=%v", len(deleted), err)
	}
	if _, err := s.Get(ctx, v.ID); !errors.Is(err, catalog.ErrNotFound) {
		t.Errorf("tras borrar, Get = %v", err)
	}
}

func TestBrandsPublicCounts(t *testing.T) {
	s := newStore(t)
	newVehicle(t, s, "toyota", "rav4", 1, catalog.StatusAvailable)
	newVehicle(t, s, "toyota", "hilux", 1, catalog.StatusReserved)
	newVehicle(t, s, "kia", "rio", 0, catalog.StatusDraft)

	brands, err := s.Brands(context.Background(), true)
	if err != nil {
		t.Fatal(err)
	}
	if len(brands) != 1 || brands[0].Slug != "toyota" || brands[0].Count != 2 {
		t.Errorf("marcas públicas = %+v", brands)
	}
}

func ids(vs []catalog.Vehicle) []int64 {
	out := make([]int64, len(vs))
	for i, v := range vs {
		out[i] = v.ID
	}
	return out
}
