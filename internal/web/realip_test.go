package web_test

import (
	"context"
	"database/sql"
	"net/http"
	"strings"
	"testing"

	"github.com/chichorivera/autto/internal/web"
)

// loginFrom intenta entrar con credenciales inválidas desde la IP indicada en
// X-Real-IP y devuelve el código HTTP.
func (c *client) loginFrom(ip string) int {
	c.t.Helper()
	req, _ := http.NewRequestWithContext(context.Background(), "POST", c.base+"/api/admin/session",
		strings.NewReader(`{"email":"x@example.com","password":"incorrecta"}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Sec-Fetch-Site", "same-origin")
	req.Header.Set("X-Real-IP", ip)
	res, err := c.http.Do(req)
	if err != nil {
		c.t.Fatal(err)
	}
	_ = res.Body.Close()
	return res.StatusCode
}

func exhaust(c *client, ip string) {
	for range 10 {
		if code := c.loginFrom(ip); code == http.StatusTooManyRequests {
			c.t.Fatalf("límite alcanzado antes de tiempo para %s", ip)
		}
	}
}

func TestClientIPHeader(t *testing.T) {
	t.Run("sin configurar se ignora la cabecera", func(t *testing.T) {
		c := newServer(t)
		exhaust(c, "203.0.113.1")
		// Cambiar la cabecera no sirve para saltarse el límite.
		if code := c.loginFrom("203.0.113.2"); code != http.StatusTooManyRequests {
			t.Fatalf("se esperaba 429 con otra X-Real-IP, dio %d", code)
		}
	})

	t.Run("configurada, el límite es por visitante", func(t *testing.T) {
		c := newServerWith(t, func(d *web.Deps, _ *sql.DB) { d.ClientIPHeader = "X-Real-IP" })
		exhaust(c, "203.0.113.1")
		if code := c.loginFrom("203.0.113.1"); code != http.StatusTooManyRequests {
			t.Fatalf("el mismo visitante debe quedar limitado, dio %d", code)
		}
		if code := c.loginFrom("203.0.113.2"); code == http.StatusTooManyRequests {
			t.Fatal("otro visitante no debe heredar el límite")
		}
		// Un valor que no es IP se ignora y se usa la IP de la conexión.
		if code := c.loginFrom("no-es-una-ip"); code == http.StatusInternalServerError {
			t.Fatal("cabecera inválida provocó un error")
		}
	})
}
