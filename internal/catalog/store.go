package catalog

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/chichorivera/autto/internal/db"
)

const timeLayout = time.RFC3339

// Store persiste el catálogo en SQLite.
type Store struct {
	db *sql.DB
}

// NewStore crea un Store sobre una conexión abierta.
func NewStore(conn *sql.DB) *Store { return &Store{db: conn} }

// ---------------------------------------------------------------------------
// Marcas y modelos

// Brands lista todas las marcas. Si publicOnly es true, solo devuelve las que
// tienen vehículos publicados e incluye el conteo.
func (s *Store) Brands(ctx context.Context, publicOnly bool) ([]Brand, error) {
	q := `SELECT b.id, b.name, b.slug, 0 FROM brands b ORDER BY b.name`
	if publicOnly {
		q = `SELECT b.id, b.name, b.slug, COUNT(v.id)
		     FROM brands b JOIN vehicles v ON v.brand_id = b.id AND v.status IN ('disponible', 'reservado')
		     GROUP BY b.id ORDER BY b.name`
	}
	rows, err := s.db.QueryContext(ctx, q)
	if err != nil {
		return nil, fmt.Errorf("listar marcas: %w", err)
	}
	defer rows.Close()
	var out []Brand
	for rows.Next() {
		var b Brand
		if err := rows.Scan(&b.ID, &b.Name, &b.Slug, &b.Count); err != nil {
			return nil, err
		}
		out = append(out, b)
	}
	return out, rows.Err()
}

// Models lista los modelos de una marca. Con publicOnly, solo los que tienen
// vehículos publicados.
func (s *Store) Models(ctx context.Context, brandID int64, publicOnly bool) ([]Model, error) {
	q := `SELECT m.id, m.brand_id, m.name, m.slug, 0 FROM models m WHERE m.brand_id = ? ORDER BY m.name`
	if publicOnly {
		q = `SELECT m.id, m.brand_id, m.name, m.slug, COUNT(v.id)
		     FROM models m JOIN vehicles v ON v.model_id = m.id AND v.status IN ('disponible', 'reservado')
		     WHERE m.brand_id = ? GROUP BY m.id ORDER BY m.name`
	}
	rows, err := s.db.QueryContext(ctx, q, brandID)
	if err != nil {
		return nil, fmt.Errorf("listar modelos: %w", err)
	}
	defer rows.Close()
	var out []Model
	for rows.Next() {
		var m Model
		if err := rows.Scan(&m.ID, &m.BrandID, &m.Name, &m.Slug, &m.Count); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

// BrandBySlug busca una marca por su slug.
func (s *Store) BrandBySlug(ctx context.Context, slug string) (Brand, error) {
	var b Brand
	err := s.db.QueryRowContext(ctx, `SELECT id, name, slug FROM brands WHERE slug = ?`, slug).
		Scan(&b.ID, &b.Name, &b.Slug)
	if errors.Is(err, sql.ErrNoRows) {
		return b, ErrNotFound
	}
	return b, err
}

// ModelBySlug busca un modelo de una marca por su slug.
func (s *Store) ModelBySlug(ctx context.Context, brandID int64, slug string) (Model, error) {
	var m Model
	err := s.db.QueryRowContext(ctx,
		`SELECT id, brand_id, name, slug FROM models WHERE brand_id = ? AND slug = ?`, brandID, slug).
		Scan(&m.ID, &m.BrandID, &m.Name, &m.Slug)
	if errors.Is(err, sql.ErrNoRows) {
		return m, ErrNotFound
	}
	return m, err
}

// CreateBrand agrega una marca nueva.
func (s *Store) CreateBrand(ctx context.Context, name string) (Brand, error) {
	b := Brand{Name: strings.TrimSpace(name), Slug: Slugify(name)}
	if b.Slug == "" {
		return b, ValidationError{"name": "Ingresa un nombre"}
	}
	res, err := s.db.ExecContext(ctx, `INSERT INTO brands (name, slug) VALUES (?, ?)`, b.Name, b.Slug)
	if err != nil {
		return b, fmt.Errorf("crear marca: %w", err)
	}
	b.ID, err = res.LastInsertId()
	return b, err
}

// CreateModel agrega un modelo a una marca.
func (s *Store) CreateModel(ctx context.Context, brandID int64, name string) (Model, error) {
	m := Model{BrandID: brandID, Name: strings.TrimSpace(name), Slug: Slugify(name)}
	if m.Slug == "" {
		return m, ValidationError{"name": "Ingresa un nombre"}
	}
	res, err := s.db.ExecContext(ctx,
		`INSERT INTO models (brand_id, name, slug) VALUES (?, ?, ?)`, m.BrandID, m.Name, m.Slug)
	if err != nil {
		return m, fmt.Errorf("crear modelo: %w", err)
	}
	m.ID, err = res.LastInsertId()
	return m, err
}

// ---------------------------------------------------------------------------
// Vehículos

const vehicleColumns = `
	v.id, v.slug, v.brand_id, b.name, b.slug, v.model_id, m.name, m.slug,
	v.version, v.year, v.km, v.price, v.price_uf, v.fuel, v.transmission, v.body,
	v.drivetrain, v.color, v.doors, v.engine_cc, v.plate, v.plate_visibility,
	v.description, v.equipment, v.status, v.featured, v.published_at, v.sold_at,
	v.ml_item_id, v.created_at, v.updated_at`

const vehicleFrom = `
	FROM vehicles v
	JOIN brands b ON b.id = v.brand_id
	JOIN models m ON m.id = v.model_id`

type scanner interface{ Scan(dest ...any) error }

func scanVehicle(row scanner) (Vehicle, error) {
	var (
		v                    Vehicle
		equipment            string
		featured             int
		published, sold, ml  sql.NullString
		priceUF              sql.NullFloat64
		createdAt, updatedAt string
	)
	err := row.Scan(
		&v.ID, &v.Slug, &v.BrandID, &v.BrandName, &v.BrandSlug, &v.ModelID, &v.ModelName, &v.ModelSlug,
		&v.Version, &v.Year, &v.Km, &v.Price, &priceUF, &v.Fuel, &v.Transmission, &v.Body,
		&v.Drivetrain, &v.Color, &v.Doors, &v.EngineCC, &v.Plate, &v.PlateVisibility,
		&v.Description, &equipment, &v.Status, &featured, &published, &sold,
		&ml, &createdAt, &updatedAt,
	)
	if err != nil {
		return v, err
	}
	v.Featured = featured == 1
	if priceUF.Valid {
		v.PriceUF = &priceUF.Float64
	}
	if ml.Valid {
		v.MLItemID = &ml.String
	}
	v.PublishedAt = parseTimePtr(published)
	v.SoldAt = parseTimePtr(sold)
	v.CreatedAt, _ = time.Parse(timeLayout, createdAt)
	v.UpdatedAt, _ = time.Parse(timeLayout, updatedAt)
	if err := json.Unmarshal([]byte(equipment), &v.Equipment); err != nil {
		v.Equipment = nil
	}
	if v.Equipment == nil {
		v.Equipment = []string{}
	}
	v.Photos = []Photo{}
	return v, nil
}

// Get devuelve un vehículo con sus fotos.
func (s *Store) Get(ctx context.Context, id int64) (Vehicle, error) {
	row := s.db.QueryRowContext(ctx, `SELECT `+vehicleColumns+vehicleFrom+` WHERE v.id = ?`, id)
	v, err := scanVehicle(row)
	if errors.Is(err, sql.ErrNoRows) {
		return v, ErrNotFound
	}
	if err != nil {
		return v, fmt.Errorf("obtener vehículo %d: %w", id, err)
	}
	photos, err := s.photosFor(ctx, []int64{id})
	if err != nil {
		return v, err
	}
	v.Photos = append(v.Photos, photos[id]...)
	return v, nil
}

// Search ejecuta una búsqueda paginada.
func (s *Store) Search(ctx context.Context, f Filter) (Page, error) {
	f = f.withDefaults()
	where, args := buildWhere(f)

	var total int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*)`+vehicleFrom+where, args...).Scan(&total); err != nil {
		return Page{}, fmt.Errorf("contar vehículos: %w", err)
	}

	// where/orderBy solo concatenan fragmentos fijos con placeholders "?".
	q := `SELECT ` + vehicleColumns + vehicleFrom + where + orderBy(f.Sort) + ` LIMIT ? OFFSET ?` //nolint:gosec // G202: ver arriba
	rows, err := s.db.QueryContext(ctx, q, append(args, f.PerPage, (f.Page-1)*f.PerPage)...)
	if err != nil {
		return Page{}, fmt.Errorf("buscar vehículos: %w", err)
	}
	defer rows.Close()

	page := Page{Items: []Vehicle{}, Total: total, Page: f.Page, PerPage: f.PerPage}
	page.TotalPages = (total + f.PerPage - 1) / f.PerPage
	ids := make([]int64, 0, f.PerPage)
	for rows.Next() {
		v, err := scanVehicle(rows)
		if err != nil {
			return Page{}, err
		}
		page.Items = append(page.Items, v)
		ids = append(ids, v.ID)
	}
	if err := rows.Err(); err != nil {
		return Page{}, err
	}

	photos, err := s.photosFor(ctx, ids)
	if err != nil {
		return Page{}, err
	}
	for i := range page.Items {
		page.Items[i].Photos = append(page.Items[i].Photos, photos[page.Items[i].ID]...)
	}
	return page, nil
}

func buildWhere(f Filter) (string, []any) {
	var (
		conds []string
		args  []any
	)
	add := func(cond string, a ...any) {
		conds = append(conds, cond)
		args = append(args, a...)
	}

	if len(f.Statuses) > 0 {
		ph := make([]string, len(f.Statuses))
		for i, st := range f.Statuses {
			ph[i] = "?"
			args = append(args, string(st))
		}
		conds = append(conds, "v.status IN ("+strings.Join(ph, ",")+")")
	} else {
		// Listado público: disponibles, reservados y, si se configuró un
		// período de gracia, los vendidos en los últimos N días (cinta "Vendido").
		if f.IncludeSoldDays > 0 {
			since := time.Now().UTC().AddDate(0, 0, -f.IncludeSoldDays).Format(timeLayout)
			add(`(v.status IN ('disponible', 'reservado') OR (v.status = 'vendido' AND v.sold_at >= ?))`, since)
		} else {
			add(`v.status IN ('disponible', 'reservado')`)
		}
	}
	if f.Brand != "" {
		add("b.slug = ?", f.Brand)
	}
	if f.Model != "" {
		add("m.slug = ?", f.Model)
	}
	if f.Query != "" {
		like := "%" + strings.ToLower(f.Query) + "%"
		add(`LOWER(b.name || ' ' || m.name || ' ' || v.version || ' ' || v.color || ' ' || v.plate) LIKE ?`, like)
	}
	if f.PriceMin > 0 {
		add("v.price >= ?", f.PriceMin)
	}
	if f.PriceMax > 0 {
		add("v.price <= ?", f.PriceMax)
	}
	if f.YearMin > 0 {
		add("v.year >= ?", f.YearMin)
	}
	if f.YearMax > 0 {
		add("v.year <= ?", f.YearMax)
	}
	if f.KmMax > 0 {
		add("v.km <= ?", f.KmMax)
	}
	if f.Body != "" {
		add("v.body = ?", f.Body)
	}
	if f.Transmission != "" {
		add("v.transmission = ?", f.Transmission)
	}
	if f.Fuel != "" {
		add("v.fuel = ?", f.Fuel)
	}
	if f.FeaturedOnly {
		add("v.featured = 1")
	}
	if f.ExcludeFeatured {
		add("v.featured = 0")
	}
	if f.ExcludeID > 0 {
		add("v.id != ?", f.ExcludeID)
	}
	if len(conds) == 0 {
		return "", nil
	}
	return " WHERE " + strings.Join(conds, " AND "), args
}

func orderBy(s Sort) string {
	// Los vendidos siempre al final para no competir con el stock disponible.
	const soldLast = " ORDER BY (v.status = 'vendido'), "
	switch s {
	case SortPriceAsc:
		return soldLast + "v.price ASC, v.id DESC"
	case SortPriceDesc:
		return soldLast + "v.price DESC, v.id DESC"
	case SortKmAsc:
		return soldLast + "v.km ASC, v.id DESC"
	case SortYearDesc:
		return soldLast + "v.year DESC, v.id DESC"
	default:
		return soldLast + "v.featured DESC, COALESCE(v.published_at, v.created_at) DESC, v.id DESC"
	}
}

// Create inserta un vehículo nuevo y completa su ID y slug.
func (s *Store) Create(ctx context.Context, v *Vehicle) error {
	v.Normalize()
	if err := v.Validate(); err != nil {
		return err
	}
	if err := s.resolveNames(ctx, v); err != nil {
		return err
	}
	v.Slug = Slugify(v.Title() + " " + v.Version + " " + fmt.Sprint(v.Year))
	applyStatusDates(v, "")

	equipment, _ := json.Marshal(v.Equipment)
	res, err := s.db.ExecContext(ctx, `
		INSERT INTO vehicles (slug, brand_id, model_id, version, year, km, price, price_uf, fuel,
			transmission, body, drivetrain, color, doors, engine_cc, plate, plate_visibility,
			description, equipment, status, featured, published_at, sold_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		v.Slug, v.BrandID, v.ModelID, v.Version, v.Year, v.Km, v.Price, v.PriceUF, v.Fuel,
		v.Transmission, v.Body, v.Drivetrain, v.Color, v.Doors, v.EngineCC, v.Plate, v.PlateVisibility,
		v.Description, string(equipment), v.Status, boolInt(v.Featured), formatTimePtr(v.PublishedAt), formatTimePtr(v.SoldAt),
	)
	if err != nil {
		return fmt.Errorf("crear vehículo: %w", err)
	}
	v.ID, err = res.LastInsertId()
	return err
}

// Update guarda los cambios de un vehículo existente.
func (s *Store) Update(ctx context.Context, v *Vehicle) error {
	v.Normalize()
	if err := v.Validate(); err != nil {
		return err
	}
	current, err := s.Get(ctx, v.ID)
	if err != nil {
		return err
	}
	if err := s.resolveNames(ctx, v); err != nil {
		return err
	}
	v.Slug = Slugify(v.Title() + " " + v.Version + " " + fmt.Sprint(v.Year))
	v.PublishedAt, v.SoldAt = current.PublishedAt, current.SoldAt
	applyStatusDates(v, current.Status)

	equipment, _ := json.Marshal(v.Equipment)
	_, err = s.db.ExecContext(ctx, `
		UPDATE vehicles SET slug = ?, brand_id = ?, model_id = ?, version = ?, year = ?, km = ?,
			price = ?, price_uf = ?, fuel = ?, transmission = ?, body = ?, drivetrain = ?, color = ?,
			doors = ?, engine_cc = ?, plate = ?, plate_visibility = ?, description = ?, equipment = ?,
			status = ?, featured = ?, published_at = ?, sold_at = ?,
			updated_at = strftime('%Y-%m-%dT%H:%M:%SZ', 'now')
		WHERE id = ?`,
		v.Slug, v.BrandID, v.ModelID, v.Version, v.Year, v.Km,
		v.Price, v.PriceUF, v.Fuel, v.Transmission, v.Body, v.Drivetrain, v.Color,
		v.Doors, v.EngineCC, v.Plate, v.PlateVisibility, v.Description, string(equipment),
		v.Status, boolInt(v.Featured), formatTimePtr(v.PublishedAt), formatTimePtr(v.SoldAt),
		v.ID,
	)
	if err != nil {
		return fmt.Errorf("actualizar vehículo %d: %w", v.ID, err)
	}
	return nil
}

// Delete elimina un vehículo y, en cascada, sus fotos de la base de datos.
// Devuelve las fotos borradas para que el llamador limpie el storage.
func (s *Store) Delete(ctx context.Context, id int64) ([]Photo, error) {
	photos, err := s.photosFor(ctx, []int64{id})
	if err != nil {
		return nil, err
	}
	res, err := s.db.ExecContext(ctx, `DELETE FROM vehicles WHERE id = ?`, id)
	if err != nil {
		return nil, fmt.Errorf("eliminar vehículo %d: %w", id, err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return nil, ErrNotFound
	}
	return photos[id], nil
}

// Duplicate copia un vehículo como borrador nuevo, sin fotos ni patente.
func (s *Store) Duplicate(ctx context.Context, id int64) (Vehicle, error) {
	v, err := s.Get(ctx, id)
	if err != nil {
		return v, err
	}
	v.ID, v.Status, v.Featured, v.Plate = 0, StatusDraft, false, ""
	v.PublishedAt, v.SoldAt, v.MLItemID, v.Photos = nil, nil, nil, []Photo{}
	if err := s.Create(ctx, &v); err != nil {
		return v, err
	}
	return s.Get(ctx, v.ID)
}

// StatusCounts devuelve la cantidad de vehículos por estado.
func (s *Store) StatusCounts(ctx context.Context) (map[Status]int, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT status, COUNT(*) FROM vehicles GROUP BY status`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[Status]int{StatusDraft: 0, StatusAvailable: 0, StatusReserved: 0, StatusSold: 0}
	for rows.Next() {
		var (
			st Status
			n  int
		)
		if err := rows.Scan(&st, &n); err != nil {
			return nil, err
		}
		out[st] = n
	}
	return out, rows.Err()
}

func (s *Store) resolveNames(ctx context.Context, v *Vehicle) error {
	err := s.db.QueryRowContext(ctx, `
		SELECT b.name, b.slug, m.name, m.slug FROM models m JOIN brands b ON b.id = m.brand_id
		WHERE m.id = ? AND b.id = ?`, v.ModelID, v.BrandID).
		Scan(&v.BrandName, &v.BrandSlug, &v.ModelName, &v.ModelSlug)
	if errors.Is(err, sql.ErrNoRows) {
		return ValidationError{"modelId": "El modelo no pertenece a la marca elegida"}
	}
	return err
}

// applyStatusDates marca la fecha de publicación y de venta según la transición de estado.
func applyStatusDates(v *Vehicle, previous Status) {
	now := time.Now().UTC().Truncate(time.Second)
	if v.Status != StatusDraft && v.PublishedAt == nil {
		v.PublishedAt = &now
	}
	switch {
	case v.Status == StatusSold && previous != StatusSold:
		v.SoldAt = &now
	case v.Status != StatusSold:
		v.SoldAt = nil
	}
}

// ---------------------------------------------------------------------------
// Fotos

// AddPhoto registra una foto ya procesada al final de la galería.
func (s *Store) AddPhoto(ctx context.Context, p *Photo) error {
	err := s.db.QueryRowContext(ctx, `
		INSERT INTO vehicle_photos (vehicle_id, key, width, height, alt, position)
		VALUES (?, ?, ?, ?, ?, (SELECT COALESCE(MAX(position) + 1, 0) FROM vehicle_photos WHERE vehicle_id = ?))
		RETURNING id, position`,
		p.VehicleID, p.Key, p.Width, p.Height, p.Alt, p.VehicleID).Scan(&p.ID, &p.Position)
	if err != nil {
		return fmt.Errorf("registrar foto: %w", err)
	}
	return nil
}

// DeletePhoto elimina una foto y compacta las posiciones.
func (s *Store) DeletePhoto(ctx context.Context, vehicleID, photoID int64) (Photo, error) {
	var p Photo
	err := db.Tx(ctx, s.db, func(tx *sql.Tx) error {
		err := tx.QueryRowContext(ctx,
			`DELETE FROM vehicle_photos WHERE id = ? AND vehicle_id = ? RETURNING id, vehicle_id, key, position`,
			photoID, vehicleID).Scan(&p.ID, &p.VehicleID, &p.Key, &p.Position)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx,
			`UPDATE vehicle_photos SET position = position - 1 WHERE vehicle_id = ? AND position > ?`,
			vehicleID, p.Position)
		return err
	})
	return p, err
}

// ReorderPhotos fija el orden de la galería; el primer ID queda como portada.
func (s *Store) ReorderPhotos(ctx context.Context, vehicleID int64, ids []int64) error {
	return db.Tx(ctx, s.db, func(tx *sql.Tx) error {
		for pos, id := range ids {
			res, err := tx.ExecContext(ctx,
				`UPDATE vehicle_photos SET position = ? WHERE id = ? AND vehicle_id = ?`, pos, id, vehicleID)
			if err != nil {
				return err
			}
			if n, _ := res.RowsAffected(); n == 0 {
				return ValidationError{"photos": fmt.Sprintf("La foto %d no pertenece al vehículo", id)}
			}
		}
		return nil
	})
}

// UpdatePhotoAlt cambia el texto alternativo de una foto.
func (s *Store) UpdatePhotoAlt(ctx context.Context, vehicleID, photoID int64, alt string) error {
	res, err := s.db.ExecContext(ctx, `UPDATE vehicle_photos SET alt = ? WHERE id = ? AND vehicle_id = ?`,
		strings.TrimSpace(alt), photoID, vehicleID)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *Store) photosFor(ctx context.Context, vehicleIDs []int64) (map[int64][]Photo, error) {
	out := make(map[int64][]Photo, len(vehicleIDs))
	if len(vehicleIDs) == 0 {
		return out, nil
	}
	ph := strings.Repeat("?,", len(vehicleIDs))
	args := make([]any, len(vehicleIDs))
	for i, id := range vehicleIDs {
		args[i] = id
	}
	const photoCols = `SELECT id, vehicle_id, key, width, height, position, alt FROM vehicle_photos WHERE vehicle_id IN (`
	q := photoCols + ph[:len(ph)-1] + `) ORDER BY vehicle_id, position` //nolint:gosec // G202: solo placeholders "?"
	rows, err := s.db.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, fmt.Errorf("listar fotos: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var p Photo
		if err := rows.Scan(&p.ID, &p.VehicleID, &p.Key, &p.Width, &p.Height, &p.Position, &p.Alt); err != nil {
			return nil, err
		}
		out[p.VehicleID] = append(out[p.VehicleID], p)
	}
	return out, rows.Err()
}

// ---------------------------------------------------------------------------
// utilidades

func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

func parseTimePtr(ns sql.NullString) *time.Time {
	if !ns.Valid || ns.String == "" {
		return nil
	}
	t, err := time.Parse(timeLayout, ns.String)
	if err != nil {
		return nil
	}
	return &t
}

func formatTimePtr(t *time.Time) any {
	if t == nil {
		return nil
	}
	return t.UTC().Format(timeLayout)
}
