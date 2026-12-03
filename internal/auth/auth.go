package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"net/mail"
	"strings"
	"time"

	"github.com/chichorivera/autto/internal/db"
)

// Role define los permisos de un usuario.
type Role string

// Roles disponibles.
const (
	RoleAdmin  Role = "admin"    // todo
	RoleSeller Role = "vendedor" // vehículos y leads
)

// SessionTTL es la duración de una sesión sin actividad.
const SessionTTL = 30 * 24 * time.Hour

// Errores de autenticación.
var (
	ErrInvalidCredentials = errors.New("email o contraseña incorrectos")
	ErrNoSession          = errors.New("sesión inválida o expirada")
	ErrEmailTaken         = errors.New("ya existe un usuario con ese email")
	ErrNoUser             = errors.New("no existe un usuario con ese email")
)

// User es una persona con acceso al panel.
type User struct {
	ID        int64     `json:"id"`
	Email     string    `json:"email"`
	Name      string    `json:"name"`
	Role      Role      `json:"role"`
	CreatedAt time.Time `json:"createdAt"`
}

// Can indica si el usuario tiene al menos el rol requerido.
func (u User) Can(required Role) bool {
	return u.Role == RoleAdmin || u.Role == required
}

// Service gestiona usuarios y sesiones.
type Service struct {
	db *sql.DB
}

// NewService crea el servicio de autenticación.
func NewService(conn *sql.DB) *Service { return &Service{db: conn} }

// CreateUser registra un usuario nuevo.
func (s *Service) CreateUser(ctx context.Context, email, name, password string, role Role) (User, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	name = strings.TrimSpace(name)
	if _, err := mail.ParseAddress(email); err != nil {
		return User{}, fmt.Errorf("email inválido: %q", email)
	}
	if name == "" {
		return User{}, errors.New("el nombre es obligatorio")
	}
	if len(password) < MinPasswordLen {
		return User{}, fmt.Errorf("la contraseña debe tener al menos %d caracteres", MinPasswordLen)
	}
	if role != RoleAdmin && role != RoleSeller {
		return User{}, fmt.Errorf("rol inválido: %q", role)
	}
	hash, err := HashPassword(password)
	if err != nil {
		return User{}, err
	}
	u := User{Email: email, Name: name, Role: role, CreatedAt: time.Now().UTC()}
	res, err := s.db.ExecContext(ctx,
		`INSERT INTO users (email, name, password_hash, role) VALUES (?, ?, ?, ?)`, email, name, hash, role)
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE") {
			return User{}, ErrEmailTaken
		}
		return User{}, fmt.Errorf("crear usuario: %w", err)
	}
	u.ID, err = res.LastInsertId()
	return u, err
}

// HasUsers indica si existe al menos un usuario (para el asistente /setup).
func (s *Service) HasUsers(ctx context.Context) (bool, error) {
	var n int
	err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM users`).Scan(&n)
	return n > 0, err
}

// Users lista todos los usuarios.
func (s *Service) Users(ctx context.Context) ([]User, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id, email, name, role, created_at FROM users ORDER BY name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []User
	for rows.Next() {
		u, err := scanUser(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, u)
	}
	return out, rows.Err()
}

// SetPassword cambia la contraseña de un usuario y cierra sus otras sesiones.
func (s *Service) SetPassword(ctx context.Context, email, password string) error {
	if len(password) < MinPasswordLen {
		return fmt.Errorf("la contraseña debe tener al menos %d caracteres", MinPasswordLen)
	}
	hash, err := HashPassword(password)
	if err != nil {
		return err
	}
	return db.Tx(ctx, s.db, func(tx *sql.Tx) error {
		var id int64
		err := tx.QueryRowContext(ctx,
			`UPDATE users SET password_hash = ?, updated_at = strftime('%Y-%m-%dT%H:%M:%SZ', 'now')
			 WHERE email = ? RETURNING id`, hash, strings.ToLower(strings.TrimSpace(email))).Scan(&id)
		if errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("no existe un usuario con email %q", email)
		}
		if err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx, `DELETE FROM sessions WHERE user_id = ?`, id)
		return err
	})
}

// Login verifica credenciales y crea una sesión. Devuelve el token en claro,
// que solo vive en la cookie; en la base de datos se guarda su hash SHA-256.
func (s *Service) Login(ctx context.Context, email, password string) (string, User, error) {
	var hash, createdAt string
	var u User
	err := s.db.QueryRowContext(ctx,
		`SELECT id, email, name, role, created_at, password_hash FROM users WHERE email = ?`,
		strings.ToLower(strings.TrimSpace(email))).
		Scan(&u.ID, &u.Email, &u.Name, &u.Role, &createdAt, &hash)
	if errors.Is(err, sql.ErrNoRows) {
		// Igualamos el costo para no revelar si el email existe.
		_, _ = VerifyPassword(password, dummyHash)
		return "", User{}, ErrInvalidCredentials
	}
	if err != nil {
		return "", User{}, err
	}
	ok, err := VerifyPassword(password, hash)
	if err != nil || !ok {
		return "", User{}, ErrInvalidCredentials
	}
	u.CreatedAt, _ = time.Parse(time.RFC3339, createdAt)

	token, err := s.StartSession(ctx, u.ID)
	if err != nil {
		return "", User{}, err
	}
	return token, u, nil
}

// StartSession crea una sesión para userID sin pedir contraseña y devuelve el
// token en claro. Úsalo solo después de verificar la identidad por otro medio
// (por ejemplo, el acceso directo del modo demo).
func (s *Service) StartSession(ctx context.Context, userID int64) (string, error) {
	token := newToken()
	expires := time.Now().UTC().Add(SessionTTL).Format(time.RFC3339)
	if _, err := s.db.ExecContext(ctx,
		`INSERT INTO sessions (token_hash, user_id, expires_at) VALUES (?, ?, ?)`,
		hashToken(token), userID, expires); err != nil {
		return "", fmt.Errorf("crear sesión: %w", err)
	}
	return token, nil
}

// UserByEmail busca un usuario por email. Devuelve ErrNoUser si no existe.
func (s *Service) UserByEmail(ctx context.Context, email string) (User, error) {
	row := s.db.QueryRowContext(ctx, `SELECT id, email, name, role, created_at FROM users WHERE email = ?`,
		strings.ToLower(strings.TrimSpace(email)))
	u, err := scanUser(row)
	if errors.Is(err, sql.ErrNoRows) {
		return User{}, ErrNoUser
	}
	return u, err
}

// Authenticate valida un token de sesión y devuelve su usuario.
func (s *Service) Authenticate(ctx context.Context, token string) (User, error) {
	if token == "" {
		return User{}, ErrNoSession
	}
	row := s.db.QueryRowContext(ctx, `
		SELECT u.id, u.email, u.name, u.role, u.created_at
		FROM sessions s JOIN users u ON u.id = s.user_id
		WHERE s.token_hash = ? AND s.expires_at > ?`,
		hashToken(token), time.Now().UTC().Format(time.RFC3339))
	u, err := scanUser(row)
	if errors.Is(err, sql.ErrNoRows) {
		return User{}, ErrNoSession
	}
	return u, err
}

// Logout elimina la sesión.
func (s *Service) Logout(ctx context.Context, token string) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM sessions WHERE token_hash = ?`, hashToken(token))
	return err
}

// PurgeExpired borra las sesiones vencidas.
func (s *Service) PurgeExpired(ctx context.Context) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM sessions WHERE expires_at <= ?`,
		time.Now().UTC().Format(time.RFC3339))
	return err
}

type scanner interface{ Scan(dest ...any) error }

func scanUser(row scanner) (User, error) {
	var u User
	var createdAt string
	if err := row.Scan(&u.ID, &u.Email, &u.Name, &u.Role, &createdAt); err != nil {
		return u, err
	}
	u.CreatedAt, _ = time.Parse(time.RFC3339, createdAt)
	return u, nil
}

func newToken() string {
	b := make([]byte, 32)
	_, _ = rand.Read(b)
	return base64.RawURLEncoding.EncodeToString(b)
}

func hashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

// dummyHash se usa para igualar el tiempo de respuesta con emails inexistentes.
var dummyHash = func() string {
	h, _ := HashPassword("autto-dummy-password")
	return h
}()
