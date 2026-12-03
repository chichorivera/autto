// Package demo carga una automotora ficticia con stock realista para mostrar
// Autto: marcas y modelos populares en Chile, versiones, precios coherentes
// con el año y el kilometraje, y fotos reales con licencia libre.
//
// Los datos vienen de un «paquete» (repositorio chichorivera/autto-demo): un
// pack.json con modelos, versiones y sets de fotos, más las fotos en JPG. Con
// él, Generate arma el stock de forma determinista y Seeder lo escribe en la
// base de datos.
package demo

import (
	"archive/tar"
	"compress/gzip"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// PackFormat es la versión del formato de pack.json que entiende este código.
const PackFormat = 1

// DefaultPackURL es el paquete oficial.
const DefaultPackURL = "https://github.com/chichorivera/autto-demo/archive/refs/heads/main.tar.gz"

// Pack es el contenido de pack.json.
type Pack struct {
	Format  int      `json:"format"`
	Dealer  Dealer   `json:"dealer"`
	Models  []Model  `json:"models"`
	Minimal []string `json:"minimal"` // IDs de sets que forman el perfil mínimo

	dir string // carpeta del paquete en disco
}

// Dealer son los datos de la automotora ficticia.
type Dealer struct {
	Name         string `json:"name"`
	Tagline      string `json:"tagline"`
	City         string `json:"city"`
	Hours        string `json:"hours"`
	BrandColor   string `json:"brandColor"`
	HeroTitle    string `json:"heroTitle"`
	HeroSubtitle string `json:"heroSubtitle"`
}

// Model es un modelo con su generación, versiones y fotos.
type Model struct {
	Brand     string    `json:"brand"` // slug de la marca en la semilla de Autto
	Model     string    `json:"model"` // slug del modelo
	BrandName string    `json:"brandName"`
	ModelName string    `json:"modelName"`
	Body      string    `json:"body"`
	Doors     int       `json:"doors"`
	Years     [2]int    `json:"years"`
	Price     int64     `json:"price"`  // CLP, último año y versión base
	Weight    int       `json:"weight"` // popularidad relativa
	Versions  []Version `json:"versions"`
	Sets      []Set     `json:"sets"`
}

// Version es una versión comercial del modelo.
type Version struct {
	Name         string  `json:"name"`
	EngineCC     int     `json:"engineCc"`
	Fuel         string  `json:"fuel"`
	Transmission string  `json:"transmission"`
	Drivetrain   string  `json:"drivetrain"`
	Factor       float64 `json:"factor"` // precio relativo a la versión base
}

// Set son las fotos de un mismo auto físico; Color es el de ese auto.
type Set struct {
	ID     string  `json:"id"`
	Color  string  `json:"color"`
	Photos []Photo `json:"photos"`
}

// Photo es una foto del paquete con su crédito.
type Photo struct {
	File   string `json:"file"`
	Width  int    `json:"width"`
	Height int    `json:"height"`
	Credit Credit `json:"credit"`
}

// Credit es la atribución que exige la licencia de la foto.
type Credit struct {
	Title      string `json:"title"`
	Author     string `json:"author"`
	License    string `json:"license"`
	LicenseURL string `json:"licenseUrl"`
	Source     string `json:"source"`
}

// LoadPack lee y valida pack.json desde dir.
func LoadPack(dir string) (*Pack, error) {
	raw, err := os.ReadFile(filepath.Join(dir, "pack.json")) //nolint:gosec // G304: ruta elegida por el operador
	if err != nil {
		return nil, fmt.Errorf("leer paquete de demo: %w", err)
	}
	var p Pack
	if err := json.Unmarshal(raw, &p); err != nil {
		return nil, fmt.Errorf("pack.json inválido: %w", err)
	}
	if p.Format != PackFormat {
		return nil, fmt.Errorf("pack.json usa el formato %d y esta versión de Autto entiende el %d", p.Format, PackFormat)
	}
	p.dir = dir
	return &p, p.validate()
}

func (p *Pack) validate() error {
	sets := map[string]bool{}
	for _, m := range p.Models {
		if m.BrandName == "" || m.ModelName == "" || len(m.Versions) == 0 || len(m.Sets) == 0 ||
			m.Years[0] > m.Years[1] || m.Price <= 0 {
			return fmt.Errorf("pack.json: el modelo %s/%s está incompleto", m.Brand, m.Model)
		}
		for _, s := range m.Sets {
			if len(s.Photos) == 0 {
				return fmt.Errorf("pack.json: el set %s no tiene fotos", s.ID)
			}
			sets[s.ID] = true
		}
	}
	if len(p.Models) == 0 {
		return errors.New("pack.json no trae modelos")
	}
	for _, id := range p.Minimal {
		if !sets[id] {
			return fmt.Errorf("pack.json: el perfil mínimo usa el set %q, que no existe", id)
		}
	}
	return nil
}

// Credits devuelve los créditos de todas las fotos, en el orden del paquete.
func (p *Pack) Credits() []Credit {
	var out []Credit
	for _, m := range p.Models {
		for _, s := range m.Sets {
			for _, ph := range s.Photos {
				out = append(out, ph.Credit)
			}
		}
	}
	return out
}

// photoPath devuelve la ruta en disco de una foto del paquete.
func (p *Pack) photoPath(ph Photo) string {
	return filepath.Join(p.dir, filepath.Clean("/"+ph.File))
}

// Download descarga un paquete .tar.gz (como el archivo de un repositorio de
// GitHub) y lo extrae en dest, reemplazando su contenido. Devuelve la carpeta
// que contiene pack.json.
func Download(ctx context.Context, url, dest string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Minute)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return "", err
	}
	res, err := http.DefaultClient.Do(req) //nolint:gosec // G704: URL elegida por el operador
	if err != nil {
		return "", fmt.Errorf("descargar paquete de demo: %w", err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return "", fmt.Errorf("descargar paquete de demo: %s respondió %s", url, res.Status)
	}

	tmp := dest + ".tmp"
	if err := os.RemoveAll(tmp); err != nil {
		return "", err
	}
	if err := extract(res.Body, tmp); err != nil {
		_ = os.RemoveAll(tmp)
		return "", err
	}
	if err := os.RemoveAll(dest); err != nil {
		return "", err
	}
	if err := os.Rename(tmp, dest); err != nil {
		return "", err
	}
	return FindPack(dest)
}

// FindPack busca pack.json en dir o en su única subcarpeta (los archivos de
// GitHub traen una carpeta raíz «repo-rama»).
func FindPack(dir string) (string, error) {
	if _, err := os.Stat(filepath.Join(dir, "pack.json")); err == nil {
		return dir, nil
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return "", err
	}
	for _, e := range entries {
		if e.IsDir() {
			sub := filepath.Join(dir, e.Name())
			if _, err := os.Stat(filepath.Join(sub, "pack.json")); err == nil {
				return sub, nil
			}
		}
	}
	return "", fmt.Errorf("no hay un pack.json en %s", dir)
}

// maxPackBytes limita lo que se extrae, por si el archivo no es lo que dice ser.
const maxPackBytes = 1 << 30

func extract(r io.Reader, dest string) error {
	gz, err := gzip.NewReader(r)
	if err != nil {
		return fmt.Errorf("el paquete no es un .tar.gz: %w", err)
	}
	defer gz.Close()
	tr := tar.NewReader(gz)
	var total int64
	for {
		h, err := tr.Next()
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return fmt.Errorf("leer paquete: %w", err)
		}
		name := filepath.Clean(h.Name)
		if filepath.IsAbs(name) || name == ".." || strings.HasPrefix(name, ".."+string(filepath.Separator)) {
			return fmt.Errorf("ruta inválida en el paquete: %q", h.Name)
		}
		target := filepath.Join(dest, name)
		switch h.Typeflag {
		case tar.TypeDir:
			if err := os.MkdirAll(target, 0o750); err != nil {
				return err
			}
		case tar.TypeReg:
			total += h.Size
			if total > maxPackBytes {
				return errors.New("el paquete supera 1 GB")
			}
			if err := os.MkdirAll(filepath.Dir(target), 0o750); err != nil {
				return err
			}
			f, err := os.OpenFile(target, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o640) //nolint:gosec // G304: ruta validada arriba
			if err != nil {
				return err
			}
			if _, err := io.CopyN(f, tr, h.Size); err != nil {
				_ = f.Close()
				return err
			}
			if err := f.Close(); err != nil {
				return err
			}
		}
	}
}
