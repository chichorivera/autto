// Package catalog modela el inventario de vehículos de la automotora:
// marcas, modelos, vehículos, fotos y búsqueda.
package catalog

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

// Status es el estado comercial de un vehículo.
type Status string

// Estados posibles de un vehículo.
const (
	StatusDraft     Status = "borrador"
	StatusAvailable Status = "disponible"
	StatusReserved  Status = "reservado"
	StatusSold      Status = "vendido"
)

// Option es un valor enumerado con su etiqueta visible.
type Option struct {
	Value string `json:"value"`
	Label string `json:"label"`
}

// Catálogos de valores enumerados. El orden es el que se muestra en la UI.
var (
	Statuses = []Option{
		{"borrador", "Borrador"},
		{"disponible", "Disponible"},
		{"reservado", "Reservado"},
		{"vendido", "Vendido"},
	}
	Fuels = []Option{
		{"bencina", "Bencina"},
		{"diesel", "Diésel"},
		{"hibrido", "Híbrido"},
		{"electrico", "Eléctrico"},
		{"gas", "Gas"},
	}
	Transmissions = []Option{{"manual", "Manual"}, {"automatica", "Automática"}}
	Bodies        = []Option{
		{"sedan", "Sedán"},
		{"hatchback", "Hatchback"},
		{"suv", "SUV"},
		{"camioneta", "Camioneta"},
		{"station", "Station wagon"},
		{"coupe", "Coupé"},
		{"convertible", "Convertible"},
		{"furgon", "Furgón"},
		{"minivan", "Minivan"},
	}
	Drivetrains      = []Option{{"4x2", "4x2"}, {"4x4", "4x4"}, {"awd", "AWD"}}
	PlateVisibilites = []Option{{"oculta", "Oculta"}, {"parcial", "Parcial"}, {"visible", "Visible"}}
)

// Label devuelve la etiqueta de value dentro de opts, o value si no existe.
func Label(opts []Option, value string) string {
	for _, o := range opts {
		if o.Value == value {
			return o.Label
		}
	}
	return value
}

func validOption(opts []Option, value string) bool {
	for _, o := range opts {
		if o.Value == value {
			return true
		}
	}
	return false
}

// Vehicle es un auto del inventario.
type Vehicle struct {
	ID              int64      `json:"id"`
	Slug            string     `json:"slug"`
	BrandID         int64      `json:"brandId"`
	BrandName       string     `json:"brandName"`
	BrandSlug       string     `json:"brandSlug"`
	ModelID         int64      `json:"modelId"`
	ModelName       string     `json:"modelName"`
	ModelSlug       string     `json:"modelSlug"`
	Version         string     `json:"version"`
	Year            int        `json:"year"`
	Km              int        `json:"km"`
	Price           int64      `json:"price"`
	PriceUF         *float64   `json:"priceUf"`
	Fuel            string     `json:"fuel"`
	Transmission    string     `json:"transmission"`
	Body            string     `json:"body"`
	Drivetrain      string     `json:"drivetrain"`
	Color           string     `json:"color"`
	Doors           int        `json:"doors"`
	EngineCC        int        `json:"engineCc"`
	Plate           string     `json:"plate"`
	PlateVisibility string     `json:"plateVisibility"`
	Description     string     `json:"description"`
	Equipment       []string   `json:"equipment"`
	Status          Status     `json:"status"`
	Featured        bool       `json:"featured"`
	PublishedAt     *time.Time `json:"publishedAt"`
	SoldAt          *time.Time `json:"soldAt"`
	MLItemID        *string    `json:"mlItemId"`
	CreatedAt       time.Time  `json:"createdAt"`
	UpdatedAt       time.Time  `json:"updatedAt"`
	Photos          []Photo    `json:"photos"`
}

// Title es el nombre comercial: "Toyota Corolla Cross".
func (v Vehicle) Title() string {
	return strings.TrimSpace(v.BrandName + " " + v.ModelName)
}

// FullTitle incluye versión y año: "Toyota Corolla Cross XLI 2.0 2022".
func (v Vehicle) FullTitle() string {
	parts := []string{v.Title()}
	if v.Version != "" {
		parts = append(parts, v.Version)
	}
	parts = append(parts, fmt.Sprint(v.Year))
	return strings.Join(parts, " ")
}

// Path es la URL pública de la ficha: /auto/{slug}-{id}.
func (v Vehicle) Path() string { return fmt.Sprintf("/auto/%s-%d", v.Slug, v.ID) }

// Cover devuelve la foto de portada, si existe.
func (v Vehicle) Cover() *Photo {
	if len(v.Photos) == 0 {
		return nil
	}
	return &v.Photos[0]
}

// IsPublic indica si el vehículo se muestra en el sitio.
func (v Vehicle) IsPublic() bool { return v.Status != StatusDraft }

// PublicPlate aplica la visibilidad configurada: "AB•• 12" para parcial.
func (v Vehicle) PublicPlate() string {
	plate := strings.ToUpper(strings.ReplaceAll(v.Plate, " ", ""))
	switch v.PlateVisibility {
	case "visible":
		return plate
	case "parcial":
		if len(plate) < 4 {
			return ""
		}
		return plate[:2] + strings.Repeat("•", len(plate)-4) + plate[len(plate)-2:]
	default:
		return ""
	}
}

// FuelLabel devuelve la etiqueta visible del combustible.
func (v Vehicle) FuelLabel() string { return Label(Fuels, v.Fuel) }

// TransmissionLabel devuelve la etiqueta visible de la transmisión.
func (v Vehicle) TransmissionLabel() string { return Label(Transmissions, v.Transmission) }

// BodyLabel devuelve la etiqueta visible de la carrocería.
func (v Vehicle) BodyLabel() string { return Label(Bodies, v.Body) }

// StatusLabel devuelve la etiqueta visible del estado.
func (v Vehicle) StatusLabel() string { return Label(Statuses, string(v.Status)) }

// DrivetrainLabel devuelve la etiqueta visible de la tracción.
func (v Vehicle) DrivetrainLabel() string { return Label(Drivetrains, v.Drivetrain) }

// ValidationError lista los errores por campo, listo para mostrarse en un formulario.
type ValidationError map[string]string

func (e ValidationError) Error() string {
	msgs := make([]string, 0, len(e))
	for field, msg := range e {
		msgs = append(msgs, field+": "+msg)
	}
	return "datos inválidos: " + strings.Join(msgs, "; ")
}

// ErrNotFound se devuelve cuando un registro no existe.
var ErrNotFound = errors.New("no encontrado")

// Normalize limpia espacios y aplica valores por defecto.
func (v *Vehicle) Normalize() {
	v.Version = strings.TrimSpace(v.Version)
	v.Color = strings.TrimSpace(v.Color)
	v.Plate = strings.ToUpper(strings.ReplaceAll(strings.TrimSpace(v.Plate), " ", ""))
	v.Description = strings.TrimSpace(v.Description)
	if v.Status == "" {
		v.Status = StatusDraft
	}
	if v.PlateVisibility == "" {
		v.PlateVisibility = "oculta"
	}
	cleaned := v.Equipment[:0]
	for _, e := range v.Equipment {
		if e = strings.TrimSpace(e); e != "" {
			cleaned = append(cleaned, e)
		}
	}
	v.Equipment = cleaned
}

// Validate comprueba las reglas de negocio de un vehículo.
func (v Vehicle) Validate() error {
	errs := ValidationError{}
	if v.BrandID == 0 {
		errs["brandId"] = "Elige una marca"
	}
	if v.ModelID == 0 {
		errs["modelId"] = "Elige un modelo"
	}
	maxYear := time.Now().Year() + 1
	if v.Year < 1950 || v.Year > maxYear {
		errs["year"] = fmt.Sprintf("El año debe estar entre 1950 y %d", maxYear)
	}
	if v.Km < 0 {
		errs["km"] = "El kilometraje no puede ser negativo"
	}
	if v.Price < 0 {
		errs["price"] = "El precio no puede ser negativo"
	}
	if v.Status != StatusDraft && v.Price == 0 {
		errs["price"] = "Ingresa el precio antes de publicar"
	}
	checks := []struct {
		field, value string
		opts         []Option
	}{
		{"fuel", v.Fuel, Fuels},
		{"transmission", v.Transmission, Transmissions},
		{"body", v.Body, Bodies},
		{"drivetrain", v.Drivetrain, Drivetrains},
		{"status", string(v.Status), Statuses},
		{"plateVisibility", v.PlateVisibility, PlateVisibilites},
	}
	for _, c := range checks {
		if !validOption(c.opts, c.value) {
			errs[c.field] = "Valor no permitido"
		}
	}
	if len(errs) > 0 {
		return errs
	}
	return nil
}

// Photo es una imagen de un vehículo. Key es el prefijo en el storage;
// las variantes viven en {Key}-{ancho}.webp.
type Photo struct {
	ID        int64  `json:"id"`
	VehicleID int64  `json:"vehicleId"`
	Key       string `json:"key"`
	Width     int    `json:"width"`
	Height    int    `json:"height"`
	Position  int    `json:"position"`
	Alt       string `json:"alt"`
}

// Brand es una marca de vehículos.
type Brand struct {
	ID    int64  `json:"id"`
	Name  string `json:"name"`
	Slug  string `json:"slug"`
	Count int    `json:"count"` // vehículos publicados (solo en listados públicos)
}

// Model es un modelo de una marca.
type Model struct {
	ID      int64  `json:"id"`
	BrandID int64  `json:"brandId"`
	Name    string `json:"name"`
	Slug    string `json:"slug"`
	Count   int    `json:"count"`
}
