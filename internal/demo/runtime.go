package demo

import (
	"context"
	"log/slog"
	"sync"
	"time"

	"github.com/chichorivera/autto/internal/auth"
)

// Runtime mantiene un sitio en modo demo: carga el stock al arrancar, lo
// reinicia periódicamente y da acceso directo al panel a los visitantes.
type Runtime struct {
	Seeder  *Seeder
	Pack    *Pack
	Profile Profile
	Every   time.Duration // cada cuánto se reinicia; 0 = nunca

	mu   sync.Mutex
	next time.Time
}

// Reset vuelve el demo a su estado inicial.
func (r *Runtime) Reset(ctx context.Context) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	st, err := r.Seeder.Load(ctx, r.Pack, r.Profile, time.Now())
	if err != nil {
		return err
	}
	if r.Every > 0 {
		r.next = time.Now().Add(r.Every)
	}
	slog.Info("demo listo", "perfil", r.Profile, "autos", st.Vehicles, "fotos", st.Photos,
		"procesadas", st.Processed, "duró", st.Took.Round(time.Millisecond).String())
	return nil
}

// Run reinicia el demo cada r.Every hasta que ctx se cancele.
func (r *Runtime) Run(ctx context.Context) {
	if r.Every <= 0 {
		return
	}
	t := time.NewTicker(r.Every)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			if err := r.Reset(ctx); err != nil {
				slog.Error("demo: no se pudo reiniciar", "err", err)
			}
		}
	}
}

// NextReset indica cuándo será el próximo reinicio (cero si no hay).
func (r *Runtime) NextReset() time.Time {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.next
}

// Session abre una sesión con el usuario de demo.
func (r *Runtime) Session(ctx context.Context) (string, auth.User, error) {
	u, err := r.Seeder.EnsureUser(ctx)
	if err != nil {
		return "", u, err
	}
	token, err := r.Seeder.Auth.StartSession(ctx, u.ID)
	return token, u, err
}

// Credits devuelve los créditos de las fotos del paquete.
func (r *Runtime) Credits() []Credit { return r.Pack.Credits() }
