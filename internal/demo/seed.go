package demo

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/chichorivera/autto/internal/auth"
	"github.com/chichorivera/autto/internal/catalog"
	"github.com/chichorivera/autto/internal/media"
	"github.com/chichorivera/autto/internal/settings"
)

// UserEmail es el usuario con el que entran los visitantes del demo. Usa un
// dominio reservado (RFC 2606) para que nunca apunte a una casilla real.
const UserEmail = "demo@example.com"

// PhotoPrefix agrupa en el storage las fotos del paquete. Se procesan una
// sola vez y sobreviven a los reinicios del demo.
const PhotoPrefix = "demo/"

// IsPackPhoto indica si key es una foto del paquete de demo.
func IsPackPhoto(key string) bool { return strings.HasPrefix(key, PhotoPrefix) }

// Seeder escribe el stock del demo en la base de datos.
type Seeder struct {
	DB       *sql.DB
	Catalog  *catalog.Store
	Settings *settings.Store
	Auth     *auth.Service
	Media    *media.Processor
	Log      *slog.Logger
}

// Stats resume una carga.
type Stats struct {
	Vehicles  int
	Photos    int
	Processed int // fotos que hubo que procesar (las demás ya estaban)
	Took      time.Duration
}

// Load reemplaza todo el stock por el del perfil: borra los vehículos
// existentes (y las fotos que subieron los visitantes), fija los ajustes de la
// automotora ficticia, asegura el usuario de demo e inserta los autos.
func (s *Seeder) Load(ctx context.Context, p *Pack, profile Profile, now time.Time) (Stats, error) {
	start := time.Now()
	plan := Generate(p, profile, now)
	st := Stats{Vehicles: len(plan)}

	n, err := s.preparePhotos(ctx, p, plan)
	if err != nil {
		return st, err
	}
	st.Processed = n
	if err := s.wipe(ctx); err != nil {
		return st, err
	}
	if err := s.saveSettings(ctx, p.Dealer); err != nil {
		return st, err
	}
	if _, err := s.EnsureUser(ctx); err != nil {
		return st, err
	}

	ids := newIDCache(s.Catalog)
	for i := range plan {
		pl := &plan[i]
		v := pl.Vehicle
		if v.BrandID, v.ModelID, err = ids.resolve(ctx, pl); err != nil {
			return st, err
		}
		if err := s.Catalog.Create(ctx, &v); err != nil {
			return st, fmt.Errorf("demo: crear %s %s: %w", pl.BrandName, pl.ModelName, err)
		}
		if err := s.backdate(ctx, v.ID, pl); err != nil {
			return st, err
		}
		for k, ph := range pl.Photos {
			photo := catalog.Photo{
				VehicleID: v.ID, Key: photoKey(ph), Width: ph.Width, Height: ph.Height,
				Alt: fmt.Sprintf("%s %s %d, foto %d", pl.BrandName, pl.ModelName, v.Year, k+1),
			}
			if err := s.Catalog.AddPhoto(ctx, &photo); err != nil {
				return st, err
			}
			st.Photos++
		}
	}
	st.Took = time.Since(start)
	return st, nil
}

// EnsureUser crea el usuario de demo (rol vendedor) si no existe.
func (s *Seeder) EnsureUser(ctx context.Context) (auth.User, error) {
	u, err := s.Auth.UserByEmail(ctx, UserEmail)
	if !errors.Is(err, auth.ErrNoUser) {
		return u, err
	}
	// Nadie usa esta contraseña: se entra con el acceso directo del demo.
	return s.Auth.CreateUser(ctx, UserEmail, "Visitante del demo", randomPassword(), auth.RoleSeller)
}

// preparePhotos procesa las fotos del paquete que aún no están en el storage.
func (s *Seeder) preparePhotos(ctx context.Context, p *Pack, plan []Planned) (int, error) {
	done := map[string]bool{}
	processed := 0
	for _, pl := range plan {
		for _, ph := range pl.Photos {
			key := photoKey(ph)
			if done[key] {
				continue
			}
			done[key] = true
			ok, err := s.Media.Exists(ctx, key)
			if err != nil {
				return processed, err
			}
			if ok {
				continue
			}
			raw, err := os.ReadFile(p.photoPath(ph))
			if err != nil {
				return processed, fmt.Errorf("demo: leer foto: %w", err)
			}
			if _, err := s.Media.ProcessAs(ctx, key, raw); err != nil {
				return processed, fmt.Errorf("demo: procesar %s: %w", ph.File, err)
			}
			processed++
			if processed%25 == 0 && s.Log != nil {
				s.Log.Info("demo: procesando fotos", "listas", processed)
			}
		}
	}
	return processed, nil
}

// wipe borra todos los vehículos y las fotos subidas por los visitantes. Las
// fotos del paquete se conservan para no procesarlas de nuevo.
func (s *Seeder) wipe(ctx context.Context) error {
	rows, err := s.DB.QueryContext(ctx, `SELECT key FROM vehicle_photos WHERE key NOT LIKE 'demo/%'`)
	if err != nil {
		return fmt.Errorf("demo: listar fotos subidas: %w", err)
	}
	defer rows.Close()
	var uploads []string
	for rows.Next() {
		var k string
		if err := rows.Scan(&k); err != nil {
			return err
		}
		uploads = append(uploads, k)
	}
	if err := rows.Err(); err != nil {
		return err
	}
	if _, err := s.DB.ExecContext(ctx, `DELETE FROM vehicles`); err != nil {
		return fmt.Errorf("demo: borrar vehículos: %w", err)
	}
	for _, k := range uploads {
		if err := s.Media.Remove(ctx, k); err != nil && s.Log != nil {
			s.Log.Warn("demo: no se pudo borrar una foto subida", "key", k, "err", err)
		}
	}
	return nil
}

// saveSettings fija los datos de la automotora ficticia. Teléfono, email y
// WhatsApp quedan vacíos para no apuntar a personas reales.
func (s *Seeder) saveSettings(ctx context.Context, d Dealer) error {
	site, err := s.Settings.Site(ctx)
	if err != nil {
		return err
	}
	site.Name, site.Tagline, site.City, site.Hours = d.Name, d.Tagline, d.City, d.Hours
	site.BrandColor, site.HeroTitle, site.HeroSubtitle = d.BrandColor, d.HeroTitle, d.HeroSubtitle
	site.WhatsApp, site.Phone, site.Email, site.Address, site.MapURL = "", "", "", "", ""
	site.Instagram, site.Facebook, site.TikTok, site.YouTube = "", "", "", ""
	site.SoldDays, site.SetupDone = 7, true
	_, err = s.Settings.Save(ctx, site)
	return err
}

// backdate reparte las fechas de publicación para que el stock parezca vivo.
func (s *Seeder) backdate(ctx context.Context, id int64, pl *Planned) error {
	pub := pl.PublishedAt.Format(time.RFC3339)
	var sold any
	if pl.SoldAt != nil {
		sold = pl.SoldAt.Format(time.RFC3339)
	}
	var published any = pub
	if pl.Vehicle.Status == catalog.StatusDraft {
		published = nil
	}
	_, err := s.DB.ExecContext(ctx,
		`UPDATE vehicles SET published_at = ?, sold_at = ?, created_at = ?, updated_at = ? WHERE id = ?`,
		published, sold, pub, pub, id)
	return err
}

// photoKey deriva la clave de storage de una foto del paquete:
// photos/toyota-rav4/1-2.webp → demo/toyota-rav4/1-2.
func photoKey(ph Photo) string {
	k := strings.TrimPrefix(ph.File, "photos/")
	k = strings.TrimSuffix(k, filepath.Ext(k))
	return PhotoPrefix + k
}

// idCache resuelve marcas y modelos por slug y crea los que falten.
type idCache struct {
	catalog *catalog.Store
	brands  map[string]int64
	models  map[string]int64
}

func newIDCache(c *catalog.Store) *idCache {
	return &idCache{catalog: c, brands: map[string]int64{}, models: map[string]int64{}}
}

func (c *idCache) resolve(ctx context.Context, pl *Planned) (brandID, modelID int64, err error) {
	brandID, ok := c.brands[pl.BrandSlug]
	if !ok {
		b, err := c.catalog.BrandBySlug(ctx, pl.BrandSlug)
		if errors.Is(err, catalog.ErrNotFound) {
			b, err = c.catalog.CreateBrand(ctx, pl.BrandName)
		}
		if err != nil {
			return 0, 0, fmt.Errorf("demo: marca %s: %w", pl.BrandSlug, err)
		}
		brandID = b.ID
		c.brands[pl.BrandSlug] = brandID
	}
	key := pl.BrandSlug + "/" + pl.ModelSlug
	modelID, ok = c.models[key]
	if !ok {
		m, err := c.catalog.ModelBySlug(ctx, brandID, pl.ModelSlug)
		if errors.Is(err, catalog.ErrNotFound) {
			m, err = c.catalog.CreateModel(ctx, brandID, pl.ModelName)
		}
		if err != nil {
			return 0, 0, fmt.Errorf("demo: modelo %s: %w", key, err)
		}
		modelID = m.ID
		c.models[key] = modelID
	}
	return brandID, modelID, nil
}

func randomPassword() string {
	b := make([]byte, 24)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}
