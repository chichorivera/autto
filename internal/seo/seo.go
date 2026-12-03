// Package seo genera datos estructurados schema.org y el sitemap.
package seo

import (
	"encoding/xml"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/chichorivera/autto/internal/catalog"
	"github.com/chichorivera/autto/internal/settings"
)

// Object es un nodo JSON-LD.
type Object = map[string]any

// fuelSchema mapea combustibles a los valores sugeridos por schema.org.
var fuelSchema = map[string]string{
	"bencina": "Gasoline", "diesel": "Diesel", "hibrido": "Hybrid", "electrico": "Electric", "gas": "LPG",
}

// Vehicle devuelve el JSON-LD Car + Offer de una ficha.
func Vehicle(v catalog.Vehicle, site settings.Site, baseURL string, images []string) Object {
	availability := "https://schema.org/InStock"
	switch v.Status {
	case catalog.StatusSold:
		availability = "https://schema.org/SoldOut"
	case catalog.StatusReserved:
		availability = "https://schema.org/LimitedAvailability"
	}

	car := Object{
		"@context":            "https://schema.org",
		"@type":               "Car",
		"name":                v.FullTitle(),
		"url":                 baseURL + v.Path(),
		"brand":               Object{"@type": "Brand", "name": v.BrandName},
		"model":               v.ModelName,
		"vehicleModelDate":    fmt.Sprint(v.Year),
		"mileageFromOdometer": Object{"@type": "QuantitativeValue", "value": v.Km, "unitCode": "KMT"},
		"vehicleTransmission": v.TransmissionLabel(),
		"fuelType":            fuelSchema[v.Fuel],
		"bodyType":            v.BodyLabel(),
		"itemCondition":       "https://schema.org/UsedCondition",
		"offers": Object{
			"@type":         "Offer",
			"price":         v.Price,
			"priceCurrency": "CLP",
			"availability":  availability,
			"url":           baseURL + v.Path(),
			"seller":        Object{"@type": "AutoDealer", "name": site.Name},
		},
	}
	if v.Version != "" {
		car["vehicleConfiguration"] = v.Version
	}
	if v.Color != "" {
		car["color"] = v.Color
	}
	if v.Doors > 0 {
		car["numberOfDoors"] = v.Doors
	}
	if v.EngineCC > 0 {
		car["vehicleEngine"] = Object{
			"@type":              "EngineSpecification",
			"engineDisplacement": Object{"@type": "QuantitativeValue", "value": v.EngineCC, "unitCode": "CMQ"},
		}
	}
	if len(images) > 0 {
		car["image"] = images
	}
	if v.Description != "" {
		car["description"] = truncate(v.Description, 500)
	}
	return car
}

// Dealer devuelve el JSON-LD AutoDealer del home.
func Dealer(site settings.Site, baseURL string) Object {
	d := Object{
		"@context": "https://schema.org",
		"@type":    "AutoDealer",
		"name":     site.Name,
		"url":      baseURL,
	}
	if site.Phone != "" {
		d["telephone"] = site.Phone
	}
	if site.Email != "" {
		d["email"] = site.Email
	}
	if site.LogoURL != "" {
		d["logo"] = absolute(baseURL, site.LogoURL)
		d["image"] = absolute(baseURL, site.LogoURL)
	}
	if site.Address != "" {
		d["address"] = Object{
			"@type":           "PostalAddress",
			"streetAddress":   site.Address,
			"addressLocality": site.City,
			"addressCountry":  "CL",
		}
	}
	var sameAs []string
	for _, u := range []string{site.Instagram, site.Facebook, site.TikTok, site.YouTube} {
		if u != "" {
			sameAs = append(sameAs, u)
		}
	}
	if len(sameAs) > 0 {
		d["sameAs"] = sameAs
	}
	return d
}

// Breadcrumbs devuelve un BreadcrumbList a partir de pares (nombre, ruta).
func Breadcrumbs(baseURL string, items ...[2]string) Object {
	list := make([]Object, len(items))
	for i, it := range items {
		list[i] = Object{"@type": "ListItem", "position": i + 1, "name": it[0], "item": baseURL + it[1]}
	}
	return Object{"@context": "https://schema.org", "@type": "BreadcrumbList", "itemListElement": list}
}

// URL es una entrada del sitemap.
type URL struct {
	Loc     string `xml:"loc"`
	LastMod string `xml:"lastmod,omitempty"`
}

// WriteSitemap escribe un sitemap.xml.
func WriteSitemap(w io.Writer, urls []URL) error {
	type urlset struct {
		XMLName xml.Name `xml:"urlset"`
		XMLNS   string   `xml:"xmlns,attr"`
		URLs    []URL    `xml:"url"`
	}
	if _, err := io.WriteString(w, xml.Header); err != nil {
		return err
	}
	enc := xml.NewEncoder(w)
	enc.Indent("", "  ")
	return enc.Encode(urlset{XMLNS: "http://www.sitemaps.org/schemas/sitemap/0.9", URLs: urls})
}

// Date formatea una fecha para lastmod.
func Date(t time.Time) string { return t.UTC().Format("2006-01-02") }

// Description recorta un texto para meta description (≈155 caracteres).
func Description(s string) string { return truncate(strings.Join(strings.Fields(s), " "), 155) }

func truncate(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	cut := string(r[:n])
	if i := strings.LastIndex(cut, " "); i > n/2 {
		cut = cut[:i]
	}
	return strings.TrimRight(cut, " ,.;:") + "…"
}

func absolute(base, u string) string {
	if strings.HasPrefix(u, "http://") || strings.HasPrefix(u, "https://") {
		return u
	}
	return base + "/" + strings.TrimPrefix(u, "/")
}
