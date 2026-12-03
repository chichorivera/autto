// Comando autto: servidor y herramientas de administración.
//
//	autto serve [--dev]               arranca el sitio
//	autto user create  -email … -name … -role admin|vendedor
//	autto user password -email …
//	autto demo [-perfil minimo|amplio] [-paquete DIR|URL] [-forzar]
//	autto version
package main

import (
	"bufio"
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"golang.org/x/term"

	"github.com/chichorivera/autto/internal/app"
	"github.com/chichorivera/autto/internal/auth"
	"github.com/chichorivera/autto/internal/demo"
)

// Variables inyectadas por GoReleaser con -ldflags.
var (
	version = "dev"
	commit  = "none"
)

const usage = `Autto — sitios para automotoras.

Uso:
  autto serve [--dev]                       Arranca el servidor
  autto user create -email E -name N [-role admin|vendedor]
                                            Crea un usuario (pide la contraseña)
  autto user password -email E              Cambia la contraseña de un usuario
  autto demo [-perfil minimo|amplio] [-paquete DIR|URL] [-forzar]
                                            Carga una automotora de ejemplo
  autto version                             Muestra la versión

Configuración por variables de entorno (o <AUTTO_DATA_DIR>/autto.env):
  AUTTO_DATA_DIR    Directorio de datos            (./data)
  AUTTO_ADDR        Dirección HTTP sin TLS         (:8080)
  AUTTO_DOMAIN      Dominio; activa HTTPS automático
  AUTTO_ACME_EMAIL  Email para Let's Encrypt
  AUTTO_BASE_URL    URL pública si hay un proxy delante
  AUTTO_DEV         Modo desarrollo (true/false)
  AUTTO_DEMO        Modo demo público: minimo | amplio (se reinicia solo)
  AUTTO_DEMO_PACK   Carpeta o URL del paquete de demo
  AUTTO_DEMO_RESET  Cada cuánto se reinicia el demo (1h)
`

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) == 0 {
		fmt.Print(usage)
		return nil
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	switch args[0] {
	case "serve":
		return serve(ctx, args[1:])
	case "user":
		return user(ctx, args[1:])
	case "demo":
		return demoCmd(ctx, args[1:])
	case "version", "--version", "-v":
		fmt.Printf("autto %s (%s)\n", version, commit)
		return nil
	case "help", "--help", "-h":
		fmt.Print(usage)
		return nil
	default:
		return fmt.Errorf("comando desconocido %q (usa `autto help`)", args[0])
	}
}

func serve(ctx context.Context, args []string) error {
	fs := flag.NewFlagSet("serve", flag.ContinueOnError)
	dev := fs.Bool("dev", false, "modo desarrollo: recarga templates y logs detallados")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *dev {
		_ = os.Setenv("AUTTO_DEV", "true")
	}
	cfg, err := app.LoadConfig()
	if err != nil {
		return err
	}
	setupLogger(cfg.Dev)

	a, err := app.Open(ctx, cfg, version)
	if err != nil {
		return err
	}
	defer func() { _ = a.Close() }()

	if has, err := a.Auth.HasUsers(ctx); err == nil && !has && cfg.Demo == "" {
		slog.Info("primera ejecución: completa el asistente", "url", cfg.DisplayURL()+"/admin/setup")
	}
	return a.Serve(ctx)
}

func user(ctx context.Context, args []string) error {
	if len(args) == 0 {
		return errors.New("uso: autto user create|password …")
	}
	fs := flag.NewFlagSet("user", flag.ContinueOnError)
	email := fs.String("email", "", "email del usuario")
	name := fs.String("name", "", "nombre visible")
	role := fs.String("role", string(auth.RoleAdmin), "admin | vendedor")
	if err := fs.Parse(args[1:]); err != nil {
		return err
	}
	if *email == "" {
		return errors.New("falta -email")
	}

	cfg, err := app.LoadConfig()
	if err != nil {
		return err
	}
	setupLogger(false)
	a, err := app.Open(ctx, cfg, version)
	if err != nil {
		return err
	}
	defer func() { _ = a.Close() }()

	password, err := readPassword()
	if err != nil {
		return err
	}
	switch args[0] {
	case "create":
		if *name == "" {
			return errors.New("falta -name")
		}
		u, err := a.Auth.CreateUser(ctx, *email, *name, password, auth.Role(*role))
		if err != nil {
			return err
		}
		fmt.Printf("Usuario creado: %s <%s> (%s)\n", u.Name, u.Email, u.Role)
	case "password":
		if err := a.Auth.SetPassword(ctx, *email, password); err != nil {
			return err
		}
		fmt.Println("Contraseña actualizada. Se cerraron las sesiones abiertas de ese usuario.")
	default:
		return fmt.Errorf("subcomando desconocido %q", args[0])
	}
	return nil
}

// readPassword lee la contraseña sin eco si hay terminal, o desde stdin (scripts).
func readPassword() (string, error) {
	if term.IsTerminal(int(os.Stdin.Fd())) { //nolint:gosec // fd pequeño
		fmt.Fprint(os.Stderr, "Contraseña: ")
		b, err := term.ReadPassword(int(os.Stdin.Fd())) //nolint:gosec // fd pequeño
		fmt.Fprintln(os.Stderr)
		return string(b), err
	}
	line, err := bufio.NewReader(os.Stdin).ReadString('\n')
	if err != nil && line == "" {
		return "", fmt.Errorf("leer contraseña desde stdin: %w", err)
	}
	return strings.TrimRight(line, "\r\n"), nil
}

func setupLogger(dev bool) {
	level := slog.LevelInfo
	var h slog.Handler
	if dev {
		level = slog.LevelDebug
		h = slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: level})
	} else {
		h = slog.NewJSONHandler(os.Stderr, &slog.HandlerOptions{Level: level})
	}
	slog.SetDefault(slog.New(h))
}

// demoCmd carga la automotora de ejemplo una vez, para probar Autto en local.
// Para un demo público que se reinicia solo, usa AUTTO_DEMO con `autto serve`.
func demoCmd(ctx context.Context, args []string) error {
	fs := flag.NewFlagSet("demo", flag.ContinueOnError)
	profileName := fs.String("perfil", string(demo.ProfileWide), "minimo (una docena de autos) | amplio (240 autos)")
	source := fs.String("paquete", "", "carpeta o URL .tar.gz del paquete (por defecto, el oficial)")
	force := fs.Bool("forzar", false, "reemplazar el stock aunque ya haya autos")
	if err := fs.Parse(args); err != nil {
		return err
	}
	profile, err := demo.ParseProfile(*profileName)
	if err != nil {
		return err
	}
	cfg, err := app.LoadConfig()
	if err != nil {
		return err
	}
	setupLogger(false)
	a, err := app.Open(ctx, cfg, version)
	if err != nil {
		return err
	}
	defer func() { _ = a.Close() }()

	counts, err := a.Catalog.StatusCounts(ctx)
	if err != nil {
		return err
	}
	total := 0
	for _, n := range counts {
		total += n
	}
	if total > 0 && !*force {
		return fmt.Errorf("la base ya tiene %d autos y el demo los reemplaza todos; si es lo que quieres, repite con -forzar", total)
	}

	pack, err := a.DemoPack(ctx, *source)
	if err != nil {
		return err
	}
	fmt.Println("Cargando el demo (la primera vez procesa las fotos y tarda unos minutos)…")
	st, err := a.DemoSeeder().Load(ctx, pack, profile, time.Now())
	if err != nil {
		return err
	}
	fmt.Printf("Listo: %d autos y %d fotos en %s.\n", st.Vehicles, st.Photos, st.Took.Round(time.Second))
	fmt.Println("Arranca con `autto serve` y abre el sitio. Para entrar al panel como administrador crea un usuario con `autto user create`.")
	return nil
}
