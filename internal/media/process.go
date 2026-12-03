package media

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"image"
	_ "image/gif" // registra decodificadores
	_ "image/jpeg"
	_ "image/png"
	"io"

	"github.com/gen2brain/webp"
	"golang.org/x/image/draw"
)

// Widths son los anchos de las variantes generadas para cada foto.
var Widths = []int{400, 800, 1600}

// MaxUploadBytes limita el tamaño de cada archivo subido.
const MaxUploadBytes = 25 << 20

// Quality es la calidad WebP (0–100). 78 da un buen equilibrio peso/nitidez en fotos de autos.
const Quality = 78

// ErrUnsupported indica un formato de imagen no soportado.
var ErrUnsupported = errors.New("formato no soportado: sube JPG, PNG o WebP")

// Processed describe una imagen procesada y guardada.
type Processed struct {
	Key    string // prefijo: las variantes son {Key}-{ancho}.webp
	Width  int    // ancho original (tras corregir orientación)
	Height int
}

// VariantKey devuelve la clave de la variante de ancho w.
func VariantKey(key string, w int) string { return fmt.Sprintf("%s-%d.webp", key, w) }

// Processor genera variantes y las guarda en un Storage.
type Processor struct {
	Storage Storage
}

// Process decodifica r, corrige la orientación EXIF y guarda una variante WebP
// por cada ancho en Widths (sin agrandar imágenes pequeñas). prefix agrupa
// las claves, por ejemplo "v/12".
func (p *Processor) Process(ctx context.Context, prefix string, r io.Reader) (Processed, error) {
	raw, err := io.ReadAll(io.LimitReader(r, MaxUploadBytes+1))
	if err != nil {
		return Processed{}, fmt.Errorf("leer imagen: %w", err)
	}
	if len(raw) > MaxUploadBytes {
		return Processed{}, fmt.Errorf("la imagen supera el máximo de %d MB", MaxUploadBytes>>20)
	}

	return p.ProcessAs(ctx, prefix+"/"+randomID(), raw)
}

// ProcessAs procesa raw y guarda sus variantes bajo una clave fija. Sirve para
// imágenes con identidad estable, como las fotos del paquete de demo.
func (p *Processor) ProcessAs(ctx context.Context, key string, raw []byte) (Processed, error) {
	img, err := decode(raw)
	if err != nil {
		return Processed{}, err
	}
	img = applyOrientation(img, exifOrientation(raw))
	b := img.Bounds()

	for _, w := range Widths {
		variant := resizeToWidth(img, w)
		var buf bytes.Buffer
		if err := webp.Encode(&buf, variant, webp.Options{Quality: Quality, Method: 4}); err != nil {
			return Processed{}, fmt.Errorf("codificar webp: %w", err)
		}
		if err := p.Storage.Put(ctx, VariantKey(key, w), &buf); err != nil {
			return Processed{}, fmt.Errorf("guardar variante %d: %w", w, err)
		}
	}
	return Processed{Key: key, Width: b.Dx(), Height: b.Dy()}, nil
}

// Exists indica si ya están guardadas las variantes de key.
func (p *Processor) Exists(ctx context.Context, key string) (bool, error) {
	for _, w := range Widths {
		ok, err := p.Storage.Exists(ctx, VariantKey(key, w))
		if err != nil || !ok {
			return false, err
		}
	}
	return true, nil
}

// Remove borra todas las variantes de key.
func (p *Processor) Remove(ctx context.Context, key string) error {
	var errs []error
	for _, w := range Widths {
		errs = append(errs, p.Storage.Delete(ctx, VariantKey(key, w)))
	}
	return errors.Join(errs...)
}

func decode(raw []byte) (image.Image, error) {
	if isWebP(raw) {
		img, err := webp.Decode(bytes.NewReader(raw))
		if err != nil {
			return nil, fmt.Errorf("decodificar webp: %w", err)
		}
		return img, nil
	}
	img, _, err := image.Decode(bytes.NewReader(raw))
	if errors.Is(err, image.ErrFormat) {
		return nil, ErrUnsupported
	}
	if err != nil {
		return nil, fmt.Errorf("decodificar imagen: %w", err)
	}
	return img, nil
}

func isWebP(b []byte) bool {
	return len(b) > 12 && string(b[0:4]) == "RIFF" && string(b[8:12]) == "WEBP"
}

func resizeToWidth(src image.Image, w int) image.Image {
	b := src.Bounds()
	if b.Dx() <= w {
		return src
	}
	h := int(float64(b.Dy()) * float64(w) / float64(b.Dx()))
	dst := image.NewRGBA(image.Rect(0, 0, w, h))
	draw.CatmullRom.Scale(dst, dst.Bounds(), src, b, draw.Src, nil)
	return dst
}

func randomID() string {
	b := make([]byte, 10)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}
