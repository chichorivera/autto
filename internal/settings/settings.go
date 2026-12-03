// Package settings guarda los ajustes del sitio (identidad, contacto, theme).
package settings

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"strings"
	"sync"
)

const siteKey = "site"

// Site son los ajustes editables desde el panel.
type Site struct {
	Name         string `json:"name"`
	Tagline      string `json:"tagline"`
	LogoURL      string `json:"logoUrl"`
	FaviconURL   string `json:"faviconUrl"`
	BrandColor   string `json:"brandColor"` // hex #RRGGBB, de él se deriva la paleta
	WhatsApp     string `json:"whatsapp"`   // solo dígitos con código de país: 56912345678
	Phone        string `json:"phone"`
	Email        string `json:"email"`
	Address      string `json:"address"`
	City         string `json:"city"`
	Hours        string `json:"hours"`
	MapURL       string `json:"mapUrl"`
	Instagram    string `json:"instagram"`
	Facebook     string `json:"facebook"`
	TikTok       string `json:"tiktok"`
	YouTube      string `json:"youtube"`
	HeroTitle    string `json:"heroTitle"`
	HeroSubtitle string `json:"heroSubtitle"`
	Theme        string `json:"theme"`
	SoldDays     int    `json:"soldDays"` // días que un vendido sigue visible con la cinta
	SetupDone    bool   `json:"setupDone"`

	// Demo lo fija el servidor en modo demo (no se guarda): sin número de
	// WhatsApp, los botones abren WhatsApp con el mensaje y sin destinatario.
	Demo bool `json:"-"`
}

// Defaults son los valores de una instalación nueva.
func Defaults() Site {
	return Site{
		Name:         "Mi Automotora",
		Tagline:      "Autos seminuevos revisados y con papeles al día",
		BrandColor:   "#1F4FD1",
		City:         "Santiago",
		Hours:        "Lunes a viernes 10:00–19:00 · Sábado 10:00–14:00",
		HeroTitle:    "Tu próximo auto ya está aquí",
		HeroSubtitle: "Revisados, con papeles al día y listos para transferir.",
		Theme:        "vitrina",
		SoldDays:     7,
	}
}

var hexColor = regexp.MustCompile(`^#[0-9A-Fa-f]{6}$`)

// Normalize limpia los campos y aplica valores por defecto.
func (s *Site) Normalize() {
	d := Defaults()
	s.Name = strings.TrimSpace(s.Name)
	s.WhatsApp = digitsOnly(s.WhatsApp)
	s.BrandColor = strings.ToUpper(strings.TrimSpace(s.BrandColor))
	if s.Name == "" {
		s.Name = d.Name
	}
	if !hexColor.MatchString(s.BrandColor) {
		s.BrandColor = d.BrandColor
	}
	if s.Theme == "" {
		s.Theme = d.Theme
	}
	if s.SoldDays < 0 || s.SoldDays > 90 {
		s.SoldDays = d.SoldDays
	}
}

// WhatsAppURL arma el enlace wa.me con un mensaje prellenado.
func (s Site) WhatsAppURL(message string) string {
	if s.WhatsApp == "" {
		if s.Demo {
			return "https://wa.me/?text=" + url.QueryEscape(message)
		}
		return ""
	}
	return "https://wa.me/" + s.WhatsApp + "?text=" + url.QueryEscape(message)
}

// Store lee y escribe los ajustes con caché en memoria.
type Store struct {
	db    *sql.DB
	mu    sync.RWMutex
	cache *Site
}

// NewStore crea el store de ajustes.
func NewStore(conn *sql.DB) *Store { return &Store{db: conn} }

// Site devuelve los ajustes actuales.
func (s *Store) Site(ctx context.Context) (Site, error) {
	s.mu.RLock()
	if s.cache != nil {
		defer s.mu.RUnlock()
		return *s.cache, nil
	}
	s.mu.RUnlock()

	site := Defaults()
	var raw string
	err := s.db.QueryRowContext(ctx, `SELECT value FROM settings WHERE key = ?`, siteKey).Scan(&raw)
	switch {
	case errors.Is(err, sql.ErrNoRows):
	case err != nil:
		return site, fmt.Errorf("leer ajustes: %w", err)
	default:
		if err := json.Unmarshal([]byte(raw), &site); err != nil {
			return site, fmt.Errorf("decodificar ajustes: %w", err)
		}
	}
	site.Normalize()

	s.mu.Lock()
	s.cache = &site
	s.mu.Unlock()
	return site, nil
}

// Save guarda los ajustes.
func (s *Store) Save(ctx context.Context, site Site) (Site, error) {
	site.Normalize()
	raw, err := json.Marshal(site)
	if err != nil {
		return site, err
	}
	_, err = s.db.ExecContext(ctx, `
		INSERT INTO settings (key, value) VALUES (?, ?)
		ON CONFLICT (key) DO UPDATE SET value = excluded.value,
			updated_at = strftime('%Y-%m-%dT%H:%M:%SZ', 'now')`, siteKey, string(raw))
	if err != nil {
		return site, fmt.Errorf("guardar ajustes: %w", err)
	}
	s.mu.Lock()
	s.cache = &site
	s.mu.Unlock()
	return site, nil
}

func digitsOnly(s string) string {
	var b strings.Builder
	for _, r := range s {
		if r >= '0' && r <= '9' {
			b.WriteRune(r)
		}
	}
	return b.String()
}
