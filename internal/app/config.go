// Package app contiene la configuración y el ensamblado (wiring) de Autto.
package app

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// Config agrupa todos los parámetros de ejecución. Se lee desde variables de
// entorno (prefijo AUTTO_) y, opcionalmente, desde <DataDir>/autto.env.
type Config struct {
	// DataDir es el directorio que contiene la base de datos, el storage,
	// los themes y los backups.
	DataDir string
	// Addr es la dirección HTTP en modo sin TLS (desarrollo o detrás de un proxy).
	Addr string
	// Domain activa HTTPS automático con Let's Encrypt cuando no está vacío.
	Domain string
	// ACMEEmail es el contacto que se registra con Let's Encrypt.
	ACMEEmail string
	// BaseURL es la URL pública canónica, sin barra final.
	BaseURL string
	// Dev activa recarga de templates en caliente y logs detallados.
	Dev bool
	// SecureCookies marca las cookies de sesión como Secure.
	SecureCookies bool
}

// DisplayURL es la URL que se muestra en los logs al arrancar.
func (c Config) DisplayURL() string {
	if c.BaseURL != "" {
		return c.BaseURL
	}
	host, port, _ := strings.Cut(c.Addr, ":")
	if host == "" {
		host = "localhost"
	}
	if port == "80" {
		return "http://" + host
	}
	return "http://" + host + ":" + port
}

// DBPath devuelve la ruta del archivo SQLite.
func (c Config) DBPath() string { return filepath.Join(c.DataDir, "autto.db") }

// StorageDir devuelve la ruta del storage local de imágenes.
func (c Config) StorageDir() string { return filepath.Join(c.DataDir, "storage") }

// ThemesDir devuelve la ruta de los themes instalados.
func (c Config) ThemesDir() string { return filepath.Join(c.DataDir, "themes") }

// BackupsDir devuelve la ruta de los backups.
func (c Config) BackupsDir() string { return filepath.Join(c.DataDir, "backups") }

// LoadConfig construye la configuración a partir del entorno.
func LoadConfig() (Config, error) {
	dataDir := env("AUTTO_DATA_DIR", "./data")
	if err := loadEnvFile(filepath.Join(dataDir, "autto.env")); err != nil {
		return Config{}, err
	}

	cfg := Config{
		DataDir:   env("AUTTO_DATA_DIR", dataDir),
		Addr:      env("AUTTO_ADDR", ":8080"),
		Domain:    env("AUTTO_DOMAIN", ""),
		ACMEEmail: env("AUTTO_ACME_EMAIL", ""),
		BaseURL:   strings.TrimSuffix(env("AUTTO_BASE_URL", ""), "/"),
		Dev:       envBool("AUTTO_DEV", false),
	}
	cfg.SecureCookies = envBool("AUTTO_SECURE_COOKIES", cfg.Domain != "")
	if cfg.BaseURL == "" && cfg.Domain != "" {
		cfg.BaseURL = "https://" + cfg.Domain
	}
	return cfg, cfg.Validate()
}

// Validate comprueba que la configuración sea coherente.
func (c Config) Validate() error {
	if c.DataDir == "" {
		return errors.New("config: AUTTO_DATA_DIR no puede estar vacío")
	}
	if c.Domain != "" && strings.ContainsAny(c.Domain, "/: ") {
		return fmt.Errorf("config: AUTTO_DOMAIN inválido %q (usa solo el host, ej. autos.midominio.cl)", c.Domain)
	}
	return nil
}

// EnsureDirs crea los directorios de datos si no existen.
func (c Config) EnsureDirs() error {
	for _, dir := range []string{c.DataDir, c.StorageDir(), c.ThemesDir(), c.BackupsDir()} {
		if err := os.MkdirAll(dir, 0o750); err != nil {
			return fmt.Errorf("crear %s: %w", dir, err)
		}
	}
	return nil
}

func env(key, fallback string) string {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		return v
	}
	return fallback
}

func envBool(key string, fallback bool) bool {
	v, ok := os.LookupEnv(key)
	if !ok {
		return fallback
	}
	b, err := strconv.ParseBool(v)
	if err != nil {
		return fallback
	}
	return b
}

// loadEnvFile carga pares CLAVE=valor sin sobrescribir variables ya definidas.
func loadEnvFile(path string) error {
	data, err := os.ReadFile(path) //nolint:gosec // ruta controlada por el operador
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("leer %s: %w", path, err)
	}
	for i, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, value, ok := strings.Cut(line, "=")
		if !ok {
			return fmt.Errorf("%s:%d: se esperaba CLAVE=valor", path, i+1)
		}
		key = strings.TrimSpace(key)
		value = strings.Trim(strings.TrimSpace(value), `"'`)
		if _, exists := os.LookupEnv(key); !exists {
			_ = os.Setenv(key, value)
		}
	}
	return nil
}
