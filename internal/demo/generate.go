package demo

import (
	"fmt"
	"math"
	"math/rand/v2"
	"slices"
	"strings"
	"time"

	"github.com/chichorivera/autto/internal/catalog"
)

// Profile define cuánto stock genera el demo.
type Profile string

// Perfiles disponibles.
const (
	ProfileMinimal Profile = "minimo" // una docena de autos escogidos: recorre el sitio en un minuto
	ProfileWide    Profile = "amplio" // 240 autos: filtros, paginación y rendimiento con stock real
)

// WideCount es la cantidad de autos del perfil amplio.
const WideCount = 240

// ParseProfile interpreta el nombre de un perfil.
func ParseProfile(s string) (Profile, error) {
	switch Profile(strings.ToLower(strings.TrimSpace(s))) {
	case ProfileMinimal, "minimal", "min":
		return ProfileMinimal, nil
	case ProfileWide, "", "wide", "full", "true":
		return ProfileWide, nil
	}
	return "", fmt.Errorf("perfil de demo desconocido %q: usa %q o %q", s, ProfileMinimal, ProfileWide)
}

// Planned es un auto listo para guardarse: el vehículo (con marca y modelo
// por slug), sus fotos y sus fechas.
type Planned struct {
	BrandSlug, ModelSlug string
	BrandName, ModelName string
	Vehicle              catalog.Vehicle
	Photos               []Photo
	PublishedAt          time.Time
	SoldAt               *time.Time
}

// Generate arma el stock del perfil. El resultado es determinista salvo por
// las fechas, que se calculan hacia atrás desde now para que el demo siempre
// se vea recién actualizado.
func Generate(p *Pack, profile Profile, now time.Time) []Planned {
	rng := rand.New(rand.NewPCG(2026, 12)) //nolint:gosec // G404: datos de ejemplo, no criptografía
	g := generator{pack: p, rng: rng, now: now}
	if profile == ProfileMinimal {
		return g.minimal()
	}
	return g.wide()
}

type generator struct {
	pack *Pack
	rng  *rand.Rand
	now  time.Time
}

func (g *generator) minimal() []Planned {
	out := make([]Planned, 0, len(g.pack.Minimal))
	for _, id := range g.pack.Minimal {
		m, s := g.pack.set(id)
		out = append(out, g.vehicle(m, s, 0))
	}
	n := len(out)
	for i := range out {
		v := &out[i].Vehicle
		switch {
		case i == n-2 && n >= 6:
			v.Status = catalog.StatusReserved
		case i == n-1 && n >= 6:
			v.Status = catalog.StatusSold
		default:
			v.Status = catalog.StatusAvailable
			v.Featured = i < 4
		}
	}
	g.dates(out, 21)
	return out
}

func (g *generator) wide() []Planned {
	counts := allocate(g.pack.Models, WideCount)
	out := make([]Planned, 0, WideCount)
	for mi, m := range g.pack.Models {
		for i := range counts[mi] {
			out = append(out, g.vehicle(m, m.Sets[i%len(m.Sets)], i/len(m.Sets)))
		}
	}
	g.rng.Shuffle(len(out), func(i, j int) { out[i], out[j] = out[j], out[i] })

	featured := 0
	for i := range out {
		v := &out[i].Vehicle
		switch r := g.rng.Float64(); {
		case r < 0.06:
			v.Status = catalog.StatusDraft
		case r < 0.11:
			v.Status = catalog.StatusSold
		case r < 0.18:
			v.Status = catalog.StatusReserved
		default:
			v.Status = catalog.StatusAvailable
			if featured < 8 && len(out[i].Photos) >= 2 && v.Year >= g.now.Year()-4 {
				v.Featured = true
				featured++
			}
		}
	}
	g.dates(out, 75)
	return out
}

// allocate reparte total entre los modelos según su peso (método del mayor resto).
func allocate(models []Model, total int) []int {
	sum := 0
	for _, m := range models {
		sum += max(m.Weight, 1)
	}
	counts := make([]int, len(models))
	type rem struct {
		i int
		r float64
	}
	rems := make([]rem, len(models))
	given := 0
	for i, m := range models {
		exact := float64(total) * float64(max(m.Weight, 1)) / float64(sum)
		counts[i] = int(exact)
		given += counts[i]
		rems[i] = rem{i, exact - float64(counts[i])}
	}
	slices.SortStableFunc(rems, func(a, b rem) int {
		switch {
		case a.r > b.r:
			return -1
		case a.r < b.r:
			return 1
		}
		return 0
	})
	for k := 0; given < total; k++ {
		counts[rems[k%len(rems)].i]++
		given++
	}
	return counts
}

// vehicle genera un auto del modelo m con las fotos del set s. reuse indica
// cuántas veces ya se usó el set: se rota la portada para que no se repita.
func (g *generator) vehicle(m Model, s Set, reuse int) Planned {
	ver := m.Versions[g.rng.IntN(len(m.Versions))]
	lastYear := min(m.Years[1], g.now.Year())
	firstYear := min(m.Years[0], lastYear)
	// El máximo de dos sorteos inclina la distribución hacia autos más nuevos.
	year := max(firstYear+g.rng.IntN(lastYear-firstYear+1), firstYear+g.rng.IntN(lastYear-firstYear+1))
	age := g.now.Year() - year

	perYear := 11_000 + g.rng.IntN(7_000)
	if m.Body == "camioneta" {
		perYear += 6_000
	}
	km := age*perYear + 1_500 + g.rng.IntN(8_000)
	km = km / 100 * 100

	photos := slices.Clone(s.Photos)
	if reuse > 0 && len(photos) > 1 {
		k := reuse % len(photos)
		photos = append(photos[k:], photos[:k]...)
	}

	v := catalog.Vehicle{
		Version:         ver.Name,
		Year:            year,
		Km:              km,
		Price:           g.price(m, ver, age, km, perYear),
		Fuel:            ver.Fuel,
		Transmission:    ver.Transmission,
		Body:            m.Body,
		Drivetrain:      ver.Drivetrain,
		Color:           s.Color,
		Doors:           m.Doors,
		EngineCC:        ver.EngineCC,
		Plate:           g.plate(year),
		PlateVisibility: "parcial",
		Equipment:       g.equipment(m, ver, year),
	}
	if g.rng.IntN(10) < 3 {
		v.PlateVisibility = "oculta"
	}
	v.Description = g.description(m.BrandName+" "+m.ModelName, v, photos)
	return Planned{
		BrandSlug: m.Brand, ModelSlug: m.Model,
		BrandName: m.BrandName, ModelName: m.ModelName,
		Vehicle: v, Photos: photos,
	}
}

// price aplica la depreciación típica del mercado chileno de usados (~6 % al
// salir del concesionario y ~8 % por año), ajusta por kilometraje y redondea
// al estilo de los avisos ($14.990.000).
func (g *generator) price(m Model, v Version, age, km, perYear int) int64 {
	p := float64(m.Price) * v.Factor * 0.94 * math.Pow(0.92, float64(age))
	if age > 0 {
		expected := float64(age * perYear)
		adj := 1 - (float64(km)-expected)/expected*0.06
		p *= math.Max(0.9, math.Min(1.06, adj))
	}
	p *= 0.96 + g.rng.Float64()*0.08
	rounded := int64(math.Ceil(p/100_000))*100_000 - 10_000
	return max(rounded, 3_990_000)
}

// plate genera una patente chilena de formato actual (BBBB10). La primera
// letra avanza con los años, como en las patentes reales.
func (g *generator) plate(year int) string {
	const letters = "BCDFGHJKLPRSTVWXYZ"
	first := map[int]byte{2014: 'G', 2015: 'H', 2016: 'H', 2017: 'J', 2018: 'K', 2019: 'K', 2020: 'L', 2021: 'P', 2022: 'R', 2023: 'S', 2024: 'T'}
	b := []byte{'F', 0, 0, 0}
	if c, ok := first[year]; ok {
		b[0] = c
	} else if year > 2024 {
		b[0] = 'V'
	}
	for i := 1; i < 4; i++ {
		b[i] = letters[g.rng.IntN(len(letters))]
	}
	return fmt.Sprintf("%s%02d", b, 10+g.rng.IntN(90))
}

func (g *generator) equipment(m Model, v Version, year int) []string {
	eq := []string{"Aire acondicionado", "Dirección asistida", "Vidrios eléctricos", "Cierre centralizado", "Airbags frontales", "ABS", "Bluetooth"}
	premium := m.Price >= 35_000_000
	level := v.Factor
	if premium {
		level += 0.3
	}
	if level >= 1.0 || m.Price >= 15_000_000 {
		eq = append(eq, "Espejos eléctricos", "Control de estabilidad", "Sensor de retroceso", "Llantas de aleación")
	}
	if year >= 2018 && (level >= 1.08 || m.Price >= 15_000_000) {
		eq = append(eq, "Pantalla táctil", "Apple CarPlay", "Android Auto")
	}
	if level >= 1.12 || m.Price >= 25_000_000 {
		eq = append(eq, "Cámara de retroceso", "Climatizador", "Control crucero", "Airbags laterales", "Neblineros")
	}
	if level >= 1.2 || premium {
		eq = append(eq, "Encendido sin llave", "Asientos de cuero")
		if g.rng.IntN(2) == 0 {
			eq = append(eq, "Sunroof")
		}
	}
	if m.Body == "suv" || m.Body == "camioneta" {
		if g.rng.IntN(3) > 0 {
			eq = append(eq, "Barras de techo")
		}
	}
	if m.Body == "camioneta" && g.rng.IntN(2) == 0 {
		eq = append(eq, "Cubre pick-up")
	}
	switch m.Model {
	case "santa-fe", "sorento", "explorer", "outlander", "land-cruiser-prado":
		eq = append(eq, "Tercera corrida de asientos")
	}
	return eq
}

var (
	intros = []string{
		"%s en excelente estado, con %s recorridos.",
		"Impecable %s, listo para transferir.",
		"%s muy bien cuidado, con %s reales.",
		"Se vende %s en estado de concesionario, %s.",
	}
	history = []string{
		"Único dueño, con mantenciones al día en servicio técnico oficial.",
		"Segundo dueño, con todas sus mantenciones documentadas.",
		"Revisión técnica y permiso de circulación al día.",
		"Neumáticos en muy buen estado y frenos recién revisados.",
		"Llave de repuesto, manuales y libro de servicio.",
		"Sin choques ni detalles de pintura: lo puedes revisar con tu mecánico.",
	}
	closings = []string{
		"Recibimos tu auto en parte de pago y te ayudamos con el financiamiento, con pie desde el 20 %.",
		"Agenda tu visita o prueba de manejo por WhatsApp.",
		"Financiamiento con crédito automotriz: te respondemos con una simulación en el día.",
	}
)

func (g *generator) description(title string, v catalog.Vehicle, photos []Photo) string {
	full := fmt.Sprintf("%s %s %d", title, v.Version, v.Year)
	intro := intros[g.rng.IntN(len(intros))]
	if strings.Count(intro, "%s") == 2 {
		intro = fmt.Sprintf(intro, full, kmText(v.Km))
	} else {
		intro = fmt.Sprintf(intro, full)
	}
	h := g.rng.Perm(len(history))
	parts := []string{
		intro + " " + history[h[0]] + " " + history[h[1]],
		closings[g.rng.IntN(len(closings))],
		"Fotos: " + creditLine(photos) + ", vía Wikimedia Commons. Datos y precio ficticios.",
	}
	return strings.Join(parts, "\n\n")
}

func kmText(km int) string {
	s := fmt.Sprint(km)
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + "." + s[i:]
	}
	return s + " km"
}

// creditLine resume autor y licencia de las fotos, sin repetir.
func creditLine(photos []Photo) string {
	var out []string
	seen := map[string]bool{}
	for _, p := range photos {
		c := p.Credit.Author + " (" + p.Credit.License + ")"
		if !seen[c] {
			seen[c] = true
			out = append(out, c)
		}
	}
	return strings.Join(out, "; ")
}

// dates reparte las publicaciones en los últimos `days` días y fija la venta
// de los vendidos en los últimos 5 días, dentro de la ventana en que el sitio
// los muestra con la cinta de vendido.
func (g *generator) dates(out []Planned, days int) {
	for i := range out {
		ago := time.Duration(g.rng.IntN(days*24*60)) * time.Minute
		out[i].PublishedAt = g.now.Add(-ago).UTC().Truncate(time.Second)
		if out[i].Vehicle.Status == catalog.StatusSold {
			sold := g.now.Add(-time.Duration(g.rng.IntN(5*24*60)) * time.Minute).UTC().Truncate(time.Second)
			if sold.Before(out[i].PublishedAt) {
				out[i].PublishedAt = sold.Add(-time.Duration(3+g.rng.IntN(40)) * 24 * time.Hour)
			}
			out[i].SoldAt = &sold
		}
	}
}

func (p *Pack) set(id string) (Model, Set) {
	for _, m := range p.Models {
		for _, s := range m.Sets {
			if s.ID == id {
				return m, s
			}
		}
	}
	panic("demo: set inexistente " + id) // validate() garantiza que existe
}
