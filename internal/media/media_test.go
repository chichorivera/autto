package media

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gen2brain/webp"
)

// jpegWithOrientation arma un JPEG mínimo con un segmento EXIF de orientación.
// Basta para el parser: no necesita datos de imagen válidos.
func jpegWithOrientation(o uint16) []byte {
	tiff := new(bytes.Buffer)
	tiff.WriteString("MM")
	_ = binary.Write(tiff, binary.BigEndian, uint16(42))
	_ = binary.Write(tiff, binary.BigEndian, uint32(8)) // offset del IFD
	_ = binary.Write(tiff, binary.BigEndian, uint16(1)) // 1 entrada
	_ = binary.Write(tiff, binary.BigEndian, uint16(0x0112))
	_ = binary.Write(tiff, binary.BigEndian, uint16(3)) // SHORT
	_ = binary.Write(tiff, binary.BigEndian, uint32(1))
	_ = binary.Write(tiff, binary.BigEndian, o)
	_ = binary.Write(tiff, binary.BigEndian, uint16(0))

	payload := append([]byte("Exif\x00\x00"), tiff.Bytes()...)
	out := []byte{0xFF, 0xD8, 0xFF, 0xE1}
	out = binary.BigEndian.AppendUint16(out, uint16(len(payload)+2))
	return append(append(out, payload...), 0xFF, 0xDA)
}

func TestExifOrientation(t *testing.T) {
	for _, o := range []uint16{1, 3, 6, 8} {
		if got := exifOrientation(jpegWithOrientation(o)); got != int(o) {
			t.Errorf("orientación %d leída como %d", o, got)
		}
	}
	if got := exifOrientation([]byte("no es un jpeg")); got != 1 {
		t.Errorf("entrada inválida debe dar 1, dio %d", got)
	}
}

func TestApplyOrientationRotates(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 4, 2))
	src.Set(0, 0, color.RGBA{255, 0, 0, 255}) // esquina superior izquierda roja
	out := applyOrientation(src, 6)           // 90° horario
	if b := out.Bounds(); b.Dx() != 2 || b.Dy() != 4 {
		t.Fatalf("dimensiones tras rotar = %v, quiero 2×4", b)
	}
	if r, _, _, _ := out.At(1, 0).RGBA(); r>>8 != 255 {
		t.Error("tras rotar 90° el píxel rojo debe quedar arriba a la derecha")
	}
}

func TestProcessGeneratesVariantsWithoutUpscaling(t *testing.T) {
	dir := t.TempDir()
	p := &Processor{Storage: NewLocalStorage(dir, "/media")}

	img := image.NewRGBA(image.Rect(0, 0, 1000, 750))
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	res, err := p.Process(context.Background(), "v/7", &buf)
	if err != nil {
		t.Fatal(err)
	}
	if res.Width != 1000 || res.Height != 750 || !strings.HasPrefix(res.Key, "v/7/") {
		t.Fatalf("resultado inesperado: %+v", res)
	}

	wantWidths := map[int]int{400: 400, 800: 800, 1600: 1000} // 1600 no agranda
	for w, want := range wantWidths {
		f, err := os.Open(filepath.Join(dir, VariantKey(res.Key, w)))
		if err != nil {
			t.Fatalf("falta la variante %d: %v", w, err)
		}
		cfg, err := webp.DecodeConfig(f)
		_ = f.Close()
		if err != nil {
			t.Fatal(err)
		}
		if cfg.Width != want {
			t.Errorf("variante %d mide %d px, quiero %d", w, cfg.Width, want)
		}
	}

	if err := p.Remove(context.Background(), res.Key); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, VariantKey(res.Key, 400))); !errors.Is(err, os.ErrNotExist) {
		t.Error("Remove debe borrar las variantes")
	}
}

func TestProcessRejectsUnsupported(t *testing.T) {
	p := &Processor{Storage: NewLocalStorage(t.TempDir(), "/media")}
	_, err := p.Process(context.Background(), "v/1", strings.NewReader("texto plano"))
	if !errors.Is(err, ErrUnsupported) {
		t.Errorf("err = %v, quiero ErrUnsupported", err)
	}
}

func TestLocalStorageRejectsTraversal(t *testing.T) {
	s := NewLocalStorage(t.TempDir(), "/media")
	if err := s.Put(context.Background(), "../../etc/passwd", strings.NewReader("x")); err != nil {
		// Clean("/../../etc/passwd") = "/etc/passwd": queda contenido dentro de Root.
		t.Fatalf("Put debía confinar la ruta dentro de Root: %v", err)
	}
	if _, err := os.Stat(filepath.Join(s.Root, "etc", "passwd")); err != nil {
		t.Errorf("el archivo debía quedar dentro de Root: %v", err)
	}
}
