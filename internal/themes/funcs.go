package themes

import (
	"encoding/json"
	"fmt"
	"html/template"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/chichorivera/autto/internal/catalog"
	"github.com/chichorivera/autto/internal/media"
)

// ImageURLFunc resuelve la URL pública de una clave de storage.
type ImageURLFunc func(key string) string

func (r *Renderer) funcs() template.FuncMap {
	return template.FuncMap{
		"money":      func(v any) string { return Money(toInt64(v)) },
		"km":         func(v any) string { return Km(int(toInt64(v))) },
		"number":     func(v any) string { return Number(toInt64(v)) },
		"list":       func(v ...any) []any { return v },
		"initial":    initial,
		"uf":         UF,
		"img":        r.img,
		"srcset":     r.srcset,
		"asset":      r.assetURL,
		"t":          func(s string) string { return s }, // i18n: reservado para multi-idioma
		"jsonld":     jsonLD,
		"brandVars":  BrandVars,
		"plural":     plural,
		"dict":       dict,
		"seq":        seq,
		"add":        func(a, b int) int { return a + b },
		"sub":        func(a, b int) int { return a - b },
		"label":      catalog.Label,
		"upper":      strings.ToUpper,
		"lower":      strings.ToLower,
		"contains":   strings.Contains,
		"paragraphs": paragraphs,
		"isoDate": func(t *time.Time) string {
			if t == nil {
				return ""
			}
			return t.Format("2006-01-02")
		},
		"safeURL": func(s string) template.URL { return template.URL(s) }, //nolint:gosec // URLs propias del sitio
	}
}

// Money formatea pesos chilenos: 12990000 → "$12.990.000".
func Money(v int64) string { return "$" + Number(v) }

// Km formatea kilometraje: 45200 → "45.200 km".
func Km(v int) string { return Number(int64(v)) + " km" }

// UF formatea un valor en UF con dos decimales: "UF 512,40".
func UF(v *float64) string {
	if v == nil {
		return ""
	}
	whole := int64(math.Floor(*v))
	cents := int64(math.Round((*v - float64(whole)) * 100))
	return fmt.Sprintf("UF %s,%02d", Number(whole), cents)
}

// Number agrega separadores de miles con punto (convención chilena).
func Number(v int64) string {
	s := strconv.FormatInt(v, 10)
	neg := strings.HasPrefix(s, "-")
	s = strings.TrimPrefix(s, "-")
	var b strings.Builder
	for i, r := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			b.WriteByte('.')
		}
		b.WriteRune(r)
	}
	if neg {
		return "-" + b.String()
	}
	return b.String()
}

// img devuelve la URL de la variante de ancho w ("400", "800", "1600") de una foto.
func (r *Renderer) img(p *catalog.Photo, w string) string {
	if p == nil {
		return r.assetURL("img/placeholder.svg")
	}
	width, err := strconv.Atoi(w)
	if err != nil {
		width = 800
	}
	return r.imageURL(media.VariantKey(p.Key, width))
}

// srcset arma el atributo srcset con todas las variantes disponibles.
func (r *Renderer) srcset(p *catalog.Photo) string {
	if p == nil {
		return ""
	}
	// Las variantes nunca superan el ancho original, así que el descriptor es
	// min(w, original) y se omiten las que resultarían idénticas.
	parts := make([]string, 0, len(media.Widths))
	last := 0
	for _, w := range media.Widths {
		actual := min(w, p.Width)
		if actual == last {
			break
		}
		parts = append(parts, fmt.Sprintf("%s %dw", r.imageURL(media.VariantKey(p.Key, w)), actual))
		last = actual
	}
	return strings.Join(parts, ", ")
}

func jsonLD(v any) (template.HTML, error) {
	b, err := json.Marshal(v)
	if err != nil {
		return "", err
	}
	// json.Marshal ya escapa <, > y & como <…, seguro dentro de <script>.
	return template.HTML(`<script type="application/ld+json">` + string(b) + `</script>`), nil //nolint:gosec // JSON escapado
}

// BrandVars genera las variables CSS del color de marca. El resto de la
// paleta (hover, fondos suaves, bordes) se deriva en CSS con color-mix().
func BrandVars(hex string) template.CSS {
	r, g, b, ok := parseHex(hex)
	if !ok {
		return ""
	}
	on := "#FFFFFF"
	if relativeLuminance(r, g, b) > 0.42 {
		on = "#16181B"
	}
	return template.CSS(fmt.Sprintf("--brand:%s;--on-brand:%s;", hex, on)) //nolint:gosec // hex validado
}

func parseHex(hex string) (r, g, b float64, ok bool) {
	if len(hex) != 7 || hex[0] != '#' {
		return 0, 0, 0, false
	}
	v, err := strconv.ParseUint(hex[1:], 16, 32)
	if err != nil {
		return 0, 0, 0, false
	}
	return float64(v>>16&0xFF) / 255, float64(v>>8&0xFF) / 255, float64(v&0xFF) / 255, true
}

// relativeLuminance según WCAG 2.x.
func relativeLuminance(r, g, b float64) float64 {
	lin := func(c float64) float64 {
		if c <= 0.03928 {
			return c / 12.92
		}
		return math.Pow((c+0.055)/1.055, 2.4)
	}
	return 0.2126*lin(r) + 0.7152*lin(g) + 0.0722*lin(b)
}

// toInt64 acepta los tipos numéricos que llegan desde los templates
// (los literales son int; los campos del dominio, int o int64).
func toInt64(v any) int64 {
	switch n := v.(type) {
	case int:
		return int64(n)
	case int64:
		return n
	case int32:
		return int64(n)
	case float64:
		return int64(n)
	default:
		return 0
	}
}

// initial devuelve la primera letra en mayúscula (respeta caracteres multibyte como Ñ).
func initial(s string) string {
	for _, r := range strings.TrimSpace(s) {
		return strings.ToUpper(string(r))
	}
	return ""
}

func plural(n int, one, many string) string {
	if n == 1 {
		return one
	}
	return many
}

func dict(kv ...any) (map[string]any, error) {
	if len(kv)%2 != 0 {
		return nil, fmt.Errorf("dict: cantidad impar de argumentos")
	}
	m := make(map[string]any, len(kv)/2)
	for i := 0; i < len(kv); i += 2 {
		k, ok := kv[i].(string)
		if !ok {
			return nil, fmt.Errorf("dict: la clave %v no es string", kv[i])
		}
		m[k] = kv[i+1]
	}
	return m, nil
}

func seq(from, to int) []int {
	if to < from {
		return nil
	}
	out := make([]int, 0, to-from+1)
	for i := from; i <= to; i++ {
		out = append(out, i)
	}
	return out
}

// paragraphs convierte texto plano en párrafos HTML escapados.
func paragraphs(s string) template.HTML {
	var b strings.Builder
	for _, p := range strings.Split(strings.ReplaceAll(s, "\r\n", "\n"), "\n\n") {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		lines := strings.Split(p, "\n")
		for i, l := range lines {
			lines[i] = template.HTMLEscapeString(l)
		}
		b.WriteString("<p>" + strings.Join(lines, "<br>") + "</p>")
	}
	return template.HTML(b.String()) //nolint:gosec // contenido escapado arriba
}
