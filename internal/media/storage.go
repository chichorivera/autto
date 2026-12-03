// Package media procesa y almacena las imágenes subidas: corrige la
// orientación, genera variantes WebP y las guarda en un Storage.
package media

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// Storage abstrae dónde viven los archivos (disco local, S3/R2…).
type Storage interface {
	// Put guarda el contenido bajo key, reemplazando si existe.
	Put(ctx context.Context, key string, r io.Reader) error
	// Delete elimina key; no falla si no existe.
	Delete(ctx context.Context, key string) error
	// Exists indica si key existe.
	Exists(ctx context.Context, key string) (bool, error)
	// URL devuelve la URL pública de key.
	URL(key string) string
}

// LocalStorage guarda los archivos en un directorio y los sirve bajo un prefijo HTTP.
type LocalStorage struct {
	Root      string // directorio en disco
	URLPrefix string // ej. "/media"
}

// NewLocalStorage crea un storage local.
func NewLocalStorage(root, urlPrefix string) *LocalStorage {
	return &LocalStorage{Root: root, URLPrefix: strings.TrimSuffix(urlPrefix, "/")}
}

func (s *LocalStorage) path(key string) (string, error) {
	clean := filepath.Clean("/" + key)
	if strings.Contains(clean, "..") {
		return "", fmt.Errorf("clave inválida %q", key)
	}
	return filepath.Join(s.Root, clean), nil
}

// Put escribe de forma atómica: primero a un temporal y luego rename.
func (s *LocalStorage) Put(_ context.Context, key string, r io.Reader) error {
	dst, err := s.path(key)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(dst), 0o750); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(dst), ".upload-*")
	if err != nil {
		return err
	}
	defer func() { _ = os.Remove(tmp.Name()) }()
	if _, err := io.Copy(tmp, r); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), dst)
}

// Delete borra el archivo.
func (s *LocalStorage) Delete(_ context.Context, key string) error {
	p, err := s.path(key)
	if err != nil {
		return err
	}
	if err := os.Remove(p); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return nil
}

// Exists indica si el archivo existe.
func (s *LocalStorage) Exists(_ context.Context, key string) (bool, error) {
	p, err := s.path(key)
	if err != nil {
		return false, err
	}
	_, err = os.Stat(p)
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	return err == nil, err
}

// URL devuelve la ruta pública.
func (s *LocalStorage) URL(key string) string {
	return s.URLPrefix + "/" + strings.TrimPrefix(key, "/")
}
