package auth_test

import (
	"context"
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"github.com/chichorivera/autto/internal/auth"
	"github.com/chichorivera/autto/internal/db"
)

func TestHashAndVerify(t *testing.T) {
	h, err := auth.HashPassword("correcta-horse")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(h, "$argon2id$v=19$m=19456,t=2,p=1$") {
		t.Errorf("formato PHC inesperado: %s", h)
	}
	if ok, _ := auth.VerifyPassword("correcta-horse", h); !ok {
		t.Error("la contraseña correcta no verificó")
	}
	if ok, _ := auth.VerifyPassword("incorrecta", h); ok {
		t.Error("una contraseña incorrecta verificó")
	}
	if _, err := auth.VerifyPassword("x", "$bcrypt$basura"); err == nil {
		t.Error("un hash con formato inválido debe dar error")
	}
}

func TestLoginSessionLifecycle(t *testing.T) {
	ctx := context.Background()
	conn, err := db.Open(ctx, filepath.Join(t.TempDir(), "a.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	svc := auth.NewService(conn)

	if _, err := svc.CreateUser(ctx, "corta@x.cl", "X", "123", auth.RoleAdmin); err == nil {
		t.Error("debe rechazar contraseñas cortas")
	}
	u, err := svc.CreateUser(ctx, " Vendedor@Autos.CL ", "Ana", "una-clave-larga", auth.RoleSeller)
	if err != nil {
		t.Fatal(err)
	}
	if u.Email != "vendedor@autos.cl" {
		t.Errorf("el email debe normalizarse, quedó %q", u.Email)
	}
	if _, err := svc.CreateUser(ctx, "vendedor@autos.cl", "Otra", "una-clave-larga", auth.RoleSeller); !errors.Is(err, auth.ErrEmailTaken) {
		t.Errorf("email duplicado: %v", err)
	}

	if _, _, err := svc.Login(ctx, "vendedor@autos.cl", "mala-clave-xx"); !errors.Is(err, auth.ErrInvalidCredentials) {
		t.Errorf("clave mala: %v", err)
	}
	if _, _, err := svc.Login(ctx, "nadie@autos.cl", "una-clave-larga"); !errors.Is(err, auth.ErrInvalidCredentials) {
		t.Errorf("email inexistente debe dar el mismo error: %v", err)
	}

	token, _, err := svc.Login(ctx, "VENDEDOR@autos.cl", "una-clave-larga")
	if err != nil {
		t.Fatal(err)
	}
	got, err := svc.Authenticate(ctx, token)
	if err != nil || got.ID != u.ID {
		t.Fatalf("Authenticate = %+v, %v", got, err)
	}
	if got.Can(auth.RoleAdmin) {
		t.Error("un vendedor no debe tener permisos de admin")
	}

	// Cambiar la contraseña cierra las sesiones existentes.
	if err := svc.SetPassword(ctx, u.Email, "otra-clave-larga"); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Authenticate(ctx, token); !errors.Is(err, auth.ErrNoSession) {
		t.Errorf("la sesión debía invalidarse tras cambiar la clave: %v", err)
	}
}
