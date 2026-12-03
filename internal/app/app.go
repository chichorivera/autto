package app

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/caddyserver/certmagic"

	"github.com/chichorivera/autto/internal/auth"
	"github.com/chichorivera/autto/internal/catalog"
	"github.com/chichorivera/autto/internal/db"
	"github.com/chichorivera/autto/internal/demo"
	"github.com/chichorivera/autto/internal/media"
	"github.com/chichorivera/autto/internal/settings"
	"github.com/chichorivera/autto/internal/themes"
	"github.com/chichorivera/autto/internal/web"
	themefs "github.com/chichorivera/autto/themes"
)

// App mantiene los servicios de una instancia de Autto.
type App struct {
	Config   Config
	DB       *sql.DB
	Auth     *auth.Service
	Catalog  *catalog.Store
	Settings *settings.Store
	Storage  *media.LocalStorage
	Version  string

	demo *demo.Runtime // solo en modo demo
}

// Open prepara los directorios, abre la base de datos y aplica migraciones.
func Open(ctx context.Context, cfg Config, version string) (*App, error) {
	if err := cfg.EnsureDirs(); err != nil {
		return nil, err
	}
	conn, err := db.Open(ctx, cfg.DBPath())
	if err != nil {
		return nil, err
	}
	return &App{
		Config:   cfg,
		DB:       conn,
		Auth:     auth.NewService(conn),
		Catalog:  catalog.NewStore(conn),
		Settings: settings.NewStore(conn),
		Storage:  media.NewLocalStorage(cfg.StorageDir(), "/media"),
		Version:  version,
	}, nil
}

// Close libera los recursos.
func (a *App) Close() error { return a.DB.Close() }

// Handler construye el handler HTTP completo.
func (a *App) Handler(ctx context.Context) (http.Handler, error) {
	site, err := a.Settings.Site(ctx)
	if err != nil {
		return nil, err
	}
	storage := a.Storage
	renderer, err := themes.NewRenderer(storage.URL, a.Config.Dev, a.themeLayers(site.Theme)...)
	if err != nil {
		return nil, err
	}
	if profile := a.Config.DemoProfile(); profile != "" && a.demo == nil {
		pack, err := a.DemoPack(ctx, a.Config.DemoPack)
		if err != nil {
			return nil, err
		}
		a.demo = &demo.Runtime{Seeder: a.DemoSeeder(), Pack: pack, Profile: profile, Every: a.Config.DemoReset}
	}
	srv := web.New(web.Deps{
		Catalog:        a.Catalog,
		Auth:           a.Auth,
		Settings:       a.Settings,
		Media:          &media.Processor{Storage: storage},
		Storage:        storage,
		Theme:          renderer,
		BaseURL:        a.Config.BaseURL,
		Dev:            a.Config.Dev,
		SecureCookies:  a.Config.SecureCookies,
		ClientIPHeader: a.Config.ClientIPHeader,
		Version:        a.Version,
		Demo:           a.demo,
	})
	return srv.Routes(), nil
}

// DemoSeeder arma el cargador de datos de demo sobre los servicios de la app.
func (a *App) DemoSeeder() *demo.Seeder {
	return &demo.Seeder{
		DB: a.DB, Catalog: a.Catalog, Settings: a.Settings, Auth: a.Auth,
		Media: &media.Processor{Storage: a.Storage}, Log: slog.Default(),
	}
}

// DemoPack obtiene el paquete de demo. source puede ser una carpeta, una URL
// .tar.gz o vacío: en ese caso se usa el ya descargado o se baja el oficial.
func (a *App) DemoPack(ctx context.Context, source string) (*demo.Pack, error) {
	var dir string
	var err error
	switch {
	case strings.HasPrefix(source, "https://") || strings.HasPrefix(source, "http://"):
		slog.Info("descargando paquete de demo", "url", source)
		dir, err = demo.Download(ctx, source, a.Config.DemoDir())
	case source != "":
		dir, err = demo.FindPack(source)
	default:
		if dir, err = demo.FindPack(a.Config.DemoDir()); err != nil {
			slog.Info("descargando paquete de demo", "url", demo.DefaultPackURL)
			dir, err = demo.Download(ctx, demo.DefaultPackURL, a.Config.DemoDir())
		}
	}
	if err != nil {
		return nil, err
	}
	return demo.LoadPack(dir)
}

// themeLayers devuelve, en orden de prioridad, el theme instalado y el default.
// En modo desarrollo el default se lee desde ./themes/vitrina para recargar en caliente.
func (a *App) themeLayers(name string) []fs.FS {
	var layers []fs.FS
	if name != "" && name != "vitrina" {
		dir := filepath.Join(a.Config.ThemesDir(), filepath.Base(name))
		if st, err := os.Stat(dir); err == nil && st.IsDir() {
			layers = append(layers, os.DirFS(dir))
		} else {
			slog.Warn("theme no encontrado, se usa Vitrina", "theme", name)
		}
	}
	if a.Config.Dev {
		if st, err := os.Stat("themes/vitrina/theme.json"); err == nil && !st.IsDir() {
			return append(layers, os.DirFS("themes/vitrina"))
		}
	}
	return append(layers, themefs.Default())
}

// Serve arranca el servidor HTTP (o HTTPS automático si hay dominio) y
// espera a que ctx se cancele para apagarse ordenadamente.
func (a *App) Serve(ctx context.Context) error {
	handler, err := a.Handler(ctx)
	if err != nil {
		return err
	}
	go a.housekeeping(ctx)
	if a.demo != nil {
		go func() {
			if err := a.demo.Reset(ctx); err != nil {
				slog.Error("demo: no se pudo cargar", "err", err)
			}
			a.demo.Run(ctx)
		}()
	}

	if a.Config.Domain != "" {
		return a.serveTLS(ctx, handler)
	}

	// Abrimos el puerto antes de anunciar, así un puerto ocupado da un error
	// claro en lugar de un "escuchando" engañoso.
	ln, err := (&net.ListenConfig{}).Listen(ctx, "tcp", a.Config.Addr)
	if err != nil {
		return fmt.Errorf("no se pudo abrir %s (¿hay otra instancia corriendo? cambia el puerto con AUTTO_ADDR=:8081): %w", a.Config.Addr, err)
	}
	srv := newHTTPServer(a.Config.Addr, handler)
	errc := make(chan error, 1)
	slog.Info("Autto escuchando", "url", a.Config.DisplayURL(), "admin", a.Config.DisplayURL()+"/admin/")
	go func() { errc <- srv.Serve(ln) }()
	select {
	case err := <-errc:
		return err
	case <-ctx.Done():
		return shutdown(srv)
	}
}

func (a *App) serveTLS(ctx context.Context, handler http.Handler) error {
	certmagic.DefaultACME.Agreed = true
	certmagic.DefaultACME.Email = a.Config.ACMEEmail
	certmagic.Default.Storage = &certmagic.FileStorage{Path: filepath.Join(a.Config.DataDir, "certs")}

	slog.Info("Autto escuchando con HTTPS automático", "url", a.Config.DisplayURL())
	errc := make(chan error, 1)
	go func() { errc <- certmagic.HTTPS([]string{a.Config.Domain}, handler) }()
	select {
	case err := <-errc:
		return err
	case <-ctx.Done():
		return nil
	}
}

// housekeeping ejecuta tareas periódicas de mantenimiento.
func (a *App) housekeeping(ctx context.Context) {
	t := time.NewTicker(6 * time.Hour)
	defer t.Stop()
	for {
		if err := a.Auth.PurgeExpired(ctx); err != nil && !errors.Is(err, context.Canceled) {
			slog.Warn("purgar sesiones", "err", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}

func newHTTPServer(addr string, h http.Handler) *http.Server {
	return &http.Server{
		Addr:              addr,
		Handler:           h,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       5 * time.Minute, // subida de fotos en conexiones lentas
		WriteTimeout:      5 * time.Minute,
		IdleTimeout:       2 * time.Minute,
	}
}

func shutdown(srv *http.Server) error {
	slog.Info("apagando…")
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		return fmt.Errorf("apagar servidor: %w", err)
	}
	return nil
}
