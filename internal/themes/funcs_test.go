package themes

import (
	"strings"
	"testing"

	"github.com/chichorivera/autto/internal/catalog"
)

func TestFormatters(t *testing.T) {
	uf := 512.4
	cases := []struct{ got, want string }{
		{Money(12990000), "$12.990.000"},
		{Money(0), "$0"},
		{Number(-1234567), "-1.234.567"},
		{Km(45200), "45.200 km"},
		{UF(&uf), "UF 512,40"},
		{UF(nil), ""},
		{initial("ñuñoa motors"), "Ñ"},
	}
	for _, c := range cases {
		if c.got != c.want {
			t.Errorf("obtuve %q, quiero %q", c.got, c.want)
		}
	}
}

func TestBrandVarsContrast(t *testing.T) {
	if got := string(BrandVars("#1F4FD1")); !strings.Contains(got, "--on-brand:#FFFFFF") {
		t.Errorf("azul oscuro debe usar texto blanco: %s", got)
	}
	if got := string(BrandVars("#F5C400")); !strings.Contains(got, "--on-brand:#16181B") {
		t.Errorf("amarillo debe usar texto oscuro: %s", got)
	}
	if got := BrandVars("rojo"); got != "" {
		t.Errorf("un color inválido no debe generar CSS: %s", got)
	}
}

func TestSrcsetNeverUpscales(t *testing.T) {
	r := &Renderer{imageURL: func(k string) string { return "/media/" + k }}
	small := &catalog.Photo{Key: "v/1/a", Width: 700}
	if got, want := r.srcset(small), "/media/v/1/a-400.webp 400w, /media/v/1/a-800.webp 700w"; got != want {
		t.Errorf("srcset = %q\nquiero    %q", got, want)
	}
}

func TestParagraphsEscapes(t *testing.T) {
	got := string(paragraphs("Hola <b>\nlínea\n\nSegundo"))
	want := "<p>Hola &lt;b&gt;<br>línea</p><p>Segundo</p>"
	if got != want {
		t.Errorf("paragraphs = %q, quiero %q", got, want)
	}
}
