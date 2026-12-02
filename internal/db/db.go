// Package db abre la base de datos SQLite y aplica las migraciones embebidas.
package db

import (
	"context"
	"database/sql"
	"embed"
	"fmt"
	"io"
	"log/slog"

	"github.com/pressly/goose/v3"
	_ "modernc.org/sqlite" // driver SQLite sin CGO
)

//go:embed migrations/*.sql
var migrations embed.FS

// pragmas aplicados a cada conexión: WAL para lecturas concurrentes,
// claves foráneas activas y espera ante bloqueos en lugar de fallar.
const pragmas = "?_pragma=journal_mode(WAL)" +
	"&_pragma=foreign_keys(ON)" +
	"&_pragma=busy_timeout(5000)" +
	"&_pragma=synchronous(NORMAL)" +
	"&_txlock=immediate"

// Open abre (o crea) la base de datos en path y la deja migrada.
func Open(ctx context.Context, path string) (*sql.DB, error) {
	conn, err := sql.Open("sqlite", "file:"+path+pragmas)
	if err != nil {
		return nil, fmt.Errorf("abrir sqlite: %w", err)
	}
	// SQLite admite un solo escritor; un pool pequeño evita contención.
	conn.SetMaxOpenConns(4)

	if err := conn.PingContext(ctx); err != nil {
		_ = conn.Close()
		return nil, fmt.Errorf("conectar sqlite: %w", err)
	}
	if err := Migrate(ctx, conn); err != nil {
		_ = conn.Close()
		return nil, err
	}
	return conn, nil
}

// Migrate aplica todas las migraciones pendientes.
func Migrate(ctx context.Context, conn *sql.DB) error {
	provider, err := goose.NewProvider(goose.DialectSQLite3, conn, mustSub(migrations, "migrations"),
		goose.WithLogger(goose.NopLogger()))
	if err != nil {
		return fmt.Errorf("preparar migraciones: %w", err)
	}
	results, err := provider.Up(ctx)
	if err != nil {
		return fmt.Errorf("aplicar migraciones: %w", err)
	}
	for _, r := range results {
		slog.Info("migración aplicada", "version", r.Source.Version, "archivo", r.Source.Path)
	}
	return nil
}

// Tx ejecuta fn dentro de una transacción y hace commit o rollback según el resultado.
func Tx(ctx context.Context, conn *sql.DB, fn func(*sql.Tx) error) (err error) {
	tx, err := conn.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("iniciar transacción: %w", err)
	}
	defer func() {
		if p := recover(); p != nil {
			_ = tx.Rollback()
			panic(p)
		}
		if err != nil {
			_ = tx.Rollback()
		}
	}()
	if err = fn(tx); err != nil {
		return err
	}
	return tx.Commit()
}

// Close cierra un recurso ignorando el error (útil en defer).
func Close(c io.Closer) { _ = c.Close() }
